// Package workers — фиксированный пул воркеров для фоновой обработки аудио.
// Очередь задач живёт в NATS JetStream (стрим AUDIO_JOBS): задачи переживают
// рестарт NATS, свободный воркер берёт следующую pull-запросом. Задачи
// ставит rooms: нарезка загруженного исходника и удаление файлов версий.
// Нарезка — это скачивание исходника из S3 -> проверка -> один прогон ffmpeg
// (громкость, пики, нарезка) -> выгрузка в S3 -> события в NATS.
package workers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	natsio "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/mxbillx/audio-approve/pkg/nats"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_cutter"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_security"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/ffmpeg_worker"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/storage"
)

// jobTimeout — предел на всю обработку одного аудио. Должен быть меньше
// ackWait, чтобы сообщение не ушло в ределивери во время работы.
const jobTimeout = 3 * time.Minute

// drainTimeout — сколько Pool.Stop ждёт штатного завершения уже взятых задач
// прежде чем прервать их и вернуть в очередь через Nak.
const drainTimeout = 30 * time.Second

// abortTimeout — сколько Pool.Stop ждёт уборки временных файлов и отправки
// Nak после принудительной отмены контекста задач.
const abortTimeout = 10 * time.Second

// maxAckPending — сколько сообщений консьюмер может держать невзятыми;
// с запасом к числу воркеров, чтобы Fetch не блокировался сервером.
const maxAckPending = 8

// ackTimeout — потолок на AckSync/Term: гарантируем, что подтверждение
// реально дошло до сервера до завершения горутины.
const ackTimeout = 5 * time.Second

// nakDelay — пауза перед повтором задачи на удаление, которой не вышло
// убрать файлы: у S3 должно быть время подняться.
const nakDelay = 5 * time.Second

// setupTimeout — потолок на создание стрима/консьюмера при старте пула.
const setupTimeout = 10 * time.Second

// maxDeliveriesAdvisory — полезная нагрузка advisory-события
// $JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.AUDIO_JOBS.transcoder-workers
// (io.nats.jetstream.advisory.v1.max_deliver).
type maxDeliveriesAdvisory struct {
	Stream    string `json:"stream"`
	Consumer  string `json:"consumer"`
	StreamSeq uint64 `json:"stream_seq"`
}

// ffmpegFailures — как отвечает каждый участок общего прогона ffmpeg: имя
// шага для лога и код audio.failed. Сам прогон падает почти всегда на
// кодировании и записи HLS — измерения лишь пропускают звук через фильтры.
var ffmpegFailures = map[ffmpeg_worker.Stage]stepFailure{
	ffmpeg_worker.StageFFmpeg: {"ffmpeg", audio.CodeCutFailed},
	ffmpeg_worker.StageLUFS:   {"lufs check", audio.CodeLufsCheckFailed},
	ffmpeg_worker.StagePeaks:  {"peaks generation", audio.CodePeaksFailed},
	ffmpeg_worker.StageCut:    {"cut", audio.CodeCutFailed},
}

// stepFailure — как отвечает шаг конвейера: имя для лога и код audio.failed.
type stepFailure struct {
	step string
	code audio.ErrorCode
}

// Pool — пул из N воркеров поверх JetStream-очереди. Stop прекращает
// приём задач, в пределах drainTimeout дожидается завершения уже взятых,
// а зависшие отменяет и возвращает в очередь через Nak.
type Pool struct {
	js jetstream.JetStream

	baseCtx   context.Context
	cancelFn  context.CancelFunc
	drainWait time.Duration
	abortWait time.Duration

	wg       sync.WaitGroup
	stopOnce sync.Once
	stopCh   chan struct{}

	pub       *nats.Publisher
	validator *audio_security.Validator
	ffmpeg    *ffmpeg_worker.Worker
	store     *pkgstorage.Client
}

// New создаёт JetStream-стрим очереди и durable-консьюмер, дочитывает
// пропущенные advisory об исчерпании MaxDeliver и запускает n воркеров.
func New(n int, pub *nats.Publisher, v *audio_security.Validator, fw *ffmpeg_worker.Worker, s *pkgstorage.Client) (*Pool, error) {
	// Остатки временных каталогов от предыдущих запусков — мусор: под каждую
	// задачу воркер создаёт свой каталог, старые никто не дочитает.
	// Best-effort: сбой очистки сервис не останавливает.
	audio_cutter.CleanupStale(audio.JobsMaxAge)
	audio_security.CleanupStale(audio.JobsMaxAge)

	js := pub.JetStream()
	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()
	// Стим и конфигурация — общие с rooms, который ставит задачи: обе стороны
	// приводят его к одному описанию в pkg/nats/audio.
	if err := audio.EnsureJobsStream(ctx, pub); err != nil {
		return nil, fmt.Errorf("ensure stream %s: %w", audio.JobsStream, err)
	}
	advStrm, err := ensureAdvisoryStream(ctx, js)
	if err != nil {
		return nil, err
	}
	jobsStrm, err := js.Stream(ctx, audio.JobsStream)
	if err != nil {
		return nil, fmt.Errorf("get stream %s: %w", audio.JobsStream, err)
	}
	// Все воркеры работают с одним общим pull-консьюмером: Fetch — это
	// отдельный pull-запрос на каждый вызов, раздачу сообщений делает
	// сервер. Отдельных подписок нет, поэтому и Unsubscribe не нужен —
	// нечего утекать; консьюмер пересоздаётся на старте пула.
	cons, err := ensureConsumer(ctx, js)
	if err != nil {
		return nil, err
	}

	baseCtx, cancelJobs := context.WithCancel(context.Background())
	p := &Pool{
		js:        js,
		baseCtx:   baseCtx,
		cancelFn:  cancelJobs,
		drainWait: drainTimeout,
		abortWait: abortTimeout,
		stopCh:    make(chan struct{}),
		pub:       pub,
		validator: v,
		ffmpeg:    fw,
		store:     s,
	}

	// Дочитываем advisory об исчерпании MaxDeliver, накопившиеся в JetStream
	// пока сервис был выключен или перезапускался, до старта воркеров.
	if err := reconcileMaxDeliveries(ctx, advStrm, jobsStrm, p.failMaxDeliveries); err != nil {
		cancelJobs()
		return nil, fmt.Errorf("reconcile max deliveries: %w", err)
	}
	// MaxDeliver глушит сообщение без ack — процесс уже умер и audio.failed
	// не отправил. Живая подписка обрабатывает новые advisory сразу, не
	// дожидаясь перезапуска.
	if err := p.watchMaxDeliveries(); err != nil {
		cancelJobs()
		return nil, err
	}

	p.wg.Add(n)
	for i := range n {
		go p.worker(i, cons)
	}
	return p, nil
}

// reconcileMaxDeliveries дочитывает из JetStream-стрима AUDIO_JOBS_ADVISORY
// все advisory об исчерпании MaxDeliver, пришедшие во время простоя/рестарта
// transcoder. Для каждого ещё живого задания вызывает onExhausted и удаляет
// его из AUDIO_JOBS; обработанный advisory удаляется из AUDIO_JOBS_ADVISORY.
func reconcileMaxDeliveries(ctx context.Context, advStrm, jobsStrm jetstream.Stream, onExhausted func(audio.TranscodeJob)) error {
	info, err := advStrm.Info(ctx)
	if err != nil {
		return fmt.Errorf("advisory stream info %s: %w", jobsAdvisoryStream, err)
	}
	if info.State.Msgs == 0 {
		return nil
	}

	remaining := info.State.Msgs
	for seq := info.State.FirstSeq; seq <= info.State.LastSeq && remaining > 0; seq++ {
		rawAdv, err := advStrm.GetMsg(ctx, seq)
		if err != nil {
			if errors.Is(err, jetstream.ErrMsgNotFound) {
				continue
			}
			log.Printf("reconcile max deliveries: get advisory %d: %v", seq, err)
			continue
		}
		remaining--

		if handleMaxDeliveriesPayload(ctx, jobsStrm, rawAdv.Data, onExhausted) {
			if err := advStrm.DeleteMsg(ctx, seq); err != nil && !errors.Is(err, jetstream.ErrMsgNotFound) {
				log.Printf("reconcile max deliveries: delete advisory %d: %v", seq, err)
			}
		}
	}
	return nil
}

// handleMaxDeliveriesPayload разбирает advisory, достаёт исходное задание
// из AUDIO_JOBS, вызывает onExhausted и удаляет мёртвое сообщение из очереди.
// Возвращает true, если advisory можно удалять (обработано, уже удалено ранее
// или безнадёжно битое); false — при временной ошибке чтения/удаления.
func handleMaxDeliveriesPayload(ctx context.Context, jobsStrm jetstream.Stream, data []byte, onExhausted func(audio.TranscodeJob)) bool {
	var adv maxDeliveriesAdvisory
	if err := json.Unmarshal(data, &adv); err != nil {
		log.Printf("max deliveries advisory: bad payload: %v", err)
		return true
	}
	if adv.Stream != audio.JobsStream || adv.Consumer != jobsDurable || adv.StreamSeq == 0 {
		return true
	}

	raw, err := jobsStrm.GetMsg(ctx, adv.StreamSeq)
	if err != nil {
		if errors.Is(err, jetstream.ErrMsgNotFound) {
			// Уже обработано живой подпиской или истекло по MaxAge.
			return true
		}
		log.Printf("max deliveries advisory: get job %d: %v", adv.StreamSeq, err)
		return false
	}

	// audio.failed шлём только для задачи на нарезку: у удаления файлов нет
	// события, его провал виден в логе.
	if raw.Subject == audio.TranscodeJobsSubject {
		var job audio.TranscodeJob
		if err := json.Unmarshal(raw.Data, &job); err != nil || job.AudioID == "" {
			log.Printf("max deliveries advisory: malformed job %d: %v", adv.StreamSeq, err)
		} else {
			log.Printf("audio %s: exhausted max deliveries, marking failed", job.AudioID)
			onExhausted(job)
		}
	} else {
		log.Printf("max deliveries advisory: %s job %d abandoned", raw.Subject, adv.StreamSeq)
	}

	// В WorkQueuePolicy сообщение после MaxDeliver остаётся в стриме —
	// удаляем его сразу, чтобы оно не занимало лимит очереди до MaxAge.
	if err := jobsStrm.DeleteMsg(ctx, adv.StreamSeq); err != nil && !errors.Is(err, jetstream.ErrMsgNotFound) {
		log.Printf("max deliveries advisory: delete dead job %d: %v", adv.StreamSeq, err)
		return false
	}
	return true
}

// watchMaxDeliveries подписывается на живой advisory об исчерпании MaxDeliver:
// по stream_seq достаём исходное сообщение из стрима, публикуем audio.failed
// и удаляем мёртвое сообщение из очереди.
func (p *Pool) watchMaxDeliveries() error {
	sub, err := p.pub.Conn().Subscribe(advisoryMaxDeliveriesSubject, func(m *natsio.Msg) {
		ctx, cancel := context.WithTimeout(context.Background(), ackTimeout)
		defer cancel()
		strm, err := p.js.Stream(ctx, audio.JobsStream)
		if err != nil {
			log.Printf("max deliveries advisory: get stream %s: %v", audio.JobsStream, err)
			return
		}
		handleMaxDeliveriesPayload(ctx, strm, m.Data, p.failMaxDeliveries)
	})
	if err != nil {
		return fmt.Errorf("subscribe max deliveries advisory: %w", err)
	}
	// Чистая подписка на advisory — соединение закрывает её сама через Close,
	// но явная автоочистка при завершении воркеров не помешает.
	p.wg.Add(1)
	go func() {
		<-p.stopCh
		_ = sub.Unsubscribe()
		p.wg.Done()
	}()
	return nil
}

// Stop прекращает приём задач и дожидается завершения уже взятых в пределах
// drainWait. Если какая-то задача не успела завершиться, отменяет её контекст
// (воркер вернёт сообщение в очередь через Nak без audio.failed) и ждёт
// уборки не дольше abortWait. Повторные вызовы ничего не делают.
func (p *Pool) Stop() {
	p.stopOnce.Do(func() { close(p.stopCh) })
	if p.drainWait <= 0 {
		p.drainWait = drainTimeout
	}
	if p.abortWait <= 0 {
		p.abortWait = abortTimeout
	}

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return
	case <-time.After(p.drainWait):
		log.Printf("workers: shutdown drain timeout (%v), cancelling in-flight jobs", p.drainWait)
		p.cancelFn()
	}

	select {
	case <-done:
	case <-time.After(p.abortWait):
		log.Printf("workers: abort timeout (%v) expired, proceeding with shutdown", p.abortWait)
	}
}

// worker в цикле забирает по одной задаче из очереди, пока не придёт
// сигнал остановки. Fetch с коротким таймаутом — пустая очередь не
// мешает завершиться.
func (p *Pool) worker(n int, cons jetstream.Consumer) {
	defer p.wg.Done()
	for {
		select {
		case <-p.stopCh:
			return
		default:
		}
		// Fetch неблокирующий: отдаёт батч с каналом сообщений; пустая
		// очередь закрывает канал с ErrTimeout — это норма, проверяем stopCh.
		batch, err := cons.Fetch(1, jetstream.FetchMaxWait(fetchWait))
		if err != nil {
			log.Printf("worker-%d: fetch: %v", n, err)
			time.Sleep(time.Second)
			continue
		}
		for msg := range batch.Messages() {
			p.handle(n, msg)
		}
		if err := batch.Error(); err != nil && err != natsio.ErrTimeout {
			// Разрыв соединения — клиент переподключается сам; без
			// паузы цикл будет крутиться вхолостую на ошибках.
			log.Printf("worker-%d: batch: %v", n, err)
			time.Sleep(time.Second)
		}
	}
}

// handle разводит задачу по subject, которым её опубликовал rooms.
func (p *Pool) handle(n int, msg jetstream.Msg) {
	switch msg.Subject() {
	case audio.TranscodeJobsSubject:
		p.handleTranscode(n, msg)
	case audio.FileDeleteJobsSubject:
		p.handleFileDelete(n, msg)
	default:
		log.Printf("worker-%d: unknown job subject %q", n, msg.Subject())
		p.term(n, msg)
	}
}

// handleTranscode закрывает задачу на нарезку ack'ом (в любом обычном исходе —
// фейл уже опубликован событием audio.failed), либо возвращает её в очередь
// через Nak при прерывании по остановке сервиса.
func (p *Pool) handleTranscode(n int, msg jetstream.Msg) {
	var job audio.TranscodeJob
	if err := json.Unmarshal(msg.Data(), &job); err != nil || !validTranscodeJob(job) {
		// Битое сообщение не имеет шансов — глушим навсегда.
		log.Printf("worker-%d: malformed transcode job: %v", n, err)
		p.term(n, msg)
		return
	}
	if p.process(n, job) {
		// Задача прервана из-за остановки сервиса — возвращаем в очередь сразу,
		// не публикуя audio.failed и не дожидаясь AckWait.
		p.nak(n, msg, 0)
		return
	}
	p.ack(n, msg)
}

// handleFileDelete убирает файлы версий из S3. Не вышло — задача возвращается
// в очередь: иначе файлы остались бы в хранилище навсегда.
func (p *Pool) handleFileDelete(n int, msg jetstream.Msg) {
	var job audio.FileDeleteJob
	if err := json.Unmarshal(msg.Data(), &job); err != nil {
		log.Printf("worker-%d: malformed file delete job: %v", n, err)
		p.term(n, msg)
		return
	}

	ctx, cancel := context.WithTimeout(p.baseCtx, jobTimeout)
	defer cancel()
	if err := storage.RemoveFiles(ctx, p.store, job.Files); err != nil {
		log.Printf("worker-%d: delete job %s: %v", n, job.JobID, err)
		p.nak(n, msg, nakDelay)
		return
	}
	log.Printf("worker-%d: delete job %s done files=%d", n, job.JobID, len(job.Files))
	p.ack(n, msg)
}

// validTranscodeJob сообщает, что в задаче есть всё, что нужно воркеру.
func validTranscodeJob(job audio.TranscodeJob) bool {
	return job.AudioID != "" && job.S3OriginalKey != "" && job.S3StreamPrefix != "" &&
		job.MaxUploadBytes > 0 && job.MaxDurationSec > 0
}

// ack закрывает успешно обработанное сообщение. DoubleAck — аналог AckSync
// из legacy API: дожидаемся подтверждения сервера, чтобы задача не ушла
// в ределивери, если сервис завершится сразу после обработки.
func (p *Pool) ack(n int, msg jetstream.Msg) {
	ctx, cancel := context.WithTimeout(context.Background(), ackTimeout)
	defer cancel()
	if err := msg.DoubleAck(ctx); err != nil {
		// Ределивери после отработанной задачи безвреден: события уже
		// опубликованы, повторная обработка перезапишет те же файлы.
		log.Printf("worker-%d: ack: %v", n, err)
	}
}

// nak возвращает сообщение в очередь (delay — пауза перед повторной
// доставкой) и ждёт, пока запрос уйдёт на сервер.
func (p *Pool) nak(n int, msg jetstream.Msg, delay time.Duration) {
	var err error
	if delay > 0 {
		err = msg.NakWithDelay(delay)
	} else {
		err = msg.Nak()
	}
	if err != nil {
		log.Printf("worker-%d: nak: %v", n, err)
	} else if p.pub != nil && p.pub.Conn() != nil {
		if err := p.pub.Conn().FlushTimeout(ackTimeout); err != nil {
			log.Printf("worker-%d: flush nak: %v", n, err)
		}
	}
}

// term глушит сообщение навсегда.
func (p *Pool) term(n int, msg jetstream.Msg) {
	if err := msg.Term(); err != nil {
		log.Printf("worker-%d: term: %v", n, err)
	}
}

// process — конвейер одного аудио: скачивание исходника из S3 -> проверка ->
// один прогон ffmpeg (громкость, пики, нарезка) -> выгрузка в S3 -> события
// в NATS. Любой шаг упал — audio.failed с кодом шага, временные каталоги в
// любом случае удаляются.
// Возвращает true, если обработка прервана остановкой пула (тогда audio.failed
// не шлём).
func (p *Pool) process(n int, job audio.TranscodeJob) (interrupted bool) {
	// src — локальная копия исходника; пустая, пока не скачана.
	var src string

	// Паника в стороннем коде не должна убить воркер: defer объявлен до
	// любой работы, чтобы поймать падение в любом месте функции.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("worker-%d: recovered panic in audio %s: %v", n, job.AudioID, r)
			if p.baseCtx.Err() == nil {
				p.fail(job, audio.CodeInternalPanic, "unexpected panic during processing")
			}
		}
		// CleanupDir выполняется последним (LIFO): сначала нарезка убирает
		// свои сегменты, потом общий временный каталог.
		audio_security.CleanupDir(src)
	}()

	// Привязываем к baseCtx пула: во время drainTimeout задача дорабатывает
	// штатно; при превышении drainTimeout Stop отменяет baseCtx, прерывая
	// скачивание из S3, ffmpeg и UploadHLS, чтобы вернуть задачу в очередь
	// через Nak.
	ctx, cancel := context.WithTimeout(p.baseCtx, jobTimeout)
	defer cancel()

	log.Printf("worker-%d: audio %s processing (room %s)", n, job.AudioID, job.RoomID)
	audio.Processing(p.pub, job.RoomID, job.AudioID, job.UserID)

	// Исходник берём из S3: туда его положил клиент, поэтому задачу выполнит
	// любой воркер и после любого рестарта.
	var err error
	if src, err = audio_security.TempFile(); err != nil {
		return p.failStep(n, job, "source download", audio.CodeSourceDownloadFailed, fmt.Errorf("create temp file: %w", err))
	}
	stageStart := time.Now()
	if err = storage.DownloadOriginal(ctx, p.store, job.S3OriginalKey, src); err != nil {
		code := audio.CodeSourceDownloadFailed
		if errors.Is(err, storage.ErrNotFound) {
			code = audio.CodeSourceNotFound
		}
		return p.failStep(n, job, "source download", code, err)
	}
	// Сколько стоял какой этап: по ним видно, где время — в сети или в ffmpeg.
	timing := fmt.Sprintf("download=%.1fs", time.Since(stageStart).Seconds())

	// Файл в хранилище положил клиент по presigned URL — верим только проверке.
	meta, vErr := p.validator.Inspect(ctx, src, job.MaxUploadBytes, job.MaxDurationSec)
	if vErr != nil {
		// Прервано остановкой сервиса — задачу вернём в очередь, файл оставляем
		// для повтора. Иначе отказ окончательный (формат, размер, длительность):
		// повторять бессмысленно, исходник убираем.
		if p.baseCtx.Err() == nil {
			storage.RemoveOriginal(ctx, p.store, job.S3OriginalKey)
		}
		return p.failStep(n, job, "source inspect", audio.CodeInvalidSource, vErr)
	}

	stageStart = time.Now()
	measured, err := p.ffmpeg.Process(ctx, src, meta.DurationSec)
	if err != nil {
		var stageErr *ffmpeg_worker.Error
		if !errors.As(err, &stageErr) {
			return p.failStep(n, job, "cut", audio.CodeCutFailed, err)
		}
		failure := ffmpegFailures[stageErr.Stage]
		return p.failStep(n, job, failure.step, failure.code, err)
	}
	defer measured.Cut.Cleanup()
	timing += fmt.Sprintf(" ffmpeg=%.1fs", time.Since(stageStart).Seconds())

	stageStart = time.Now()
	res, err := storage.UploadHLS(ctx, p.store, job.S3StreamPrefix, measured.Cut)
	if err != nil {
		return p.failStep(n, job, "s3 upload", audio.CodeS3UploadFailed, err)
	}
	timing += fmt.Sprintf(" upload=%.1fs", time.Since(stageStart).Seconds())

	audio.Ready(
		p.pub, job.RoomID, job.AudioID, job.UserID,
		res.ManifestKey, meta.DurationSec, measured.LUFS, measured.Peaks,
	)
	log.Printf("worker-%d: audio %s audio.ready published prefix=%s files=%d segments=%d bytes=%d lufs=%.1f %s",
		n, job.AudioID, res.Prefix, res.UploadedFiles, measured.Cut.SegmentCount, res.TotalBytes, measured.LUFS, timing)
	return false
}

// failStep обрабатывает ошибку шага конвейера. Во время остановки сервиса
// задача прерывается (вернётся в очередь через Nak, без audio.failed) —
// возвращает true; иначе публикует audio.failed с кодом шага.
func (p *Pool) failStep(n int, job audio.TranscodeJob, step string, code audio.ErrorCode, err error) bool {
	if p.baseCtx.Err() != nil {
		log.Printf("worker-%d: audio %s interrupted by shutdown at %s", n, job.AudioID, step)
		return true
	}
	log.Printf("worker-%d: audio %s %s failed: %v", n, job.AudioID, step, err)
	p.fail(job, code, err.Error())
	return false
}

// fail публикует audio.failed с кодом этапа и текстом ошибки.
func (p *Pool) fail(job audio.TranscodeJob, code audio.ErrorCode, message string) {
	audio.Failed(p.pub, job.RoomID, job.AudioID, job.UserID, code, message)
}

func (p *Pool) failMaxDeliveries(job audio.TranscodeJob) {
	p.fail(job, audio.CodeMaxDeliveries, "job delivery attempts exhausted (worker crashed repeatedly)")
}
