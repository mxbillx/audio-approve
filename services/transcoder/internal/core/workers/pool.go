// Package workers — фиксированный пул воркеров для фоновой обработки
// загруженных аудио: скачивание исходника из S3 -> lufs -> нарезка ->
// выгрузка в S3 -> события в NATS. Очередь задач живёт в NATS JetStream
// (subject audio.jobs): задачи переживают рестарт NATS, свободный воркер
// берёт следующую pull-запросом.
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
	"github.com/mxbillx/audio-approve/services/transcoder/internal/lufs_checker"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/peak_generator"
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

// setupTimeout — потолок на создание стрима/консьюмера при старте пула.
const setupTimeout = 10 * time.Second

var (
	// ErrPoolStopped — Submit после Stop: задача не принята, сервис останавливается.
	ErrPoolStopped = errors.New("worker pool is stopped")
	// ErrQueueFull — очередь временно забита или NATS не ответил на ack:
	// задача не принята, можно повторить с задержкой.
	ErrQueueFull = errors.New("job queue is full, retry later")
	// ErrPublishFailed — публикация задачи не удалась по не-временной
	// причине (битый payload, отказ сервера): повтор не гарантирован.
	ErrPublishFailed = errors.New("job publish failed")
)

// maxDeliveriesAdvisory — полезная нагрузка advisory-события
// $JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES.AUDIO_JOBS.transcoder-workers
// (io.nats.jetstream.advisory.v1.max_deliver).
type maxDeliveriesAdvisory struct {
	Stream    string `json:"stream"`
	Consumer  string `json:"consumer"`
	StreamSeq uint64 `json:"stream_seq"`
}

// Pool — пул из N воркеров поверх JetStream-очереди. Stop прекращает
// приём задач, в пределах drainTimeout дожидается завершения уже взятых,
// а зависшие отменяет и возвращает в очередь через Nak.
type Pool struct {
	js      jetstream.JetStream
	subject string

	baseCtx  context.Context
	cancelFn context.CancelFunc

	drainWait time.Duration
	abortWait time.Duration

	wg      sync.WaitGroup
	stopMu  sync.Mutex
	stopCh  chan struct{}
	stopped bool

	pub    *nats.Publisher
	lufs   *lufs_checker.Checker
	cutter *audio_cutter.Cutter
	store  *pkgstorage.Client
}

// New создаёт JetStream-стрим и durable-консьюмер очереди задач, дочитывает
// пропущенные advisory об исчерпании MaxDeliver и запускает n воркеров.
func New(n int, js jetstream.JetStream, jobsSubject string, pub *nats.Publisher, l *lufs_checker.Checker, c *audio_cutter.Cutter, s *pkgstorage.Client) (*Pool, error) {
	// Остатки временных каталогов от предыдущих запусков — мусор: под каждую
	// задачу воркер создаёт свой каталог, старые никто не дочитает.
	// Best-effort: сбой очистки сервис не останавливает.
	audio_cutter.CleanupStale(streamMaxAge)
	audio_security.CleanupStale(streamMaxAge)

	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()
	if err := ensureJobsStream(ctx, js, jobsSubject); err != nil {
		return nil, err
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
		subject:   jobsSubject,
		baseCtx:   baseCtx,
		cancelFn:  cancelJobs,
		drainWait: drainTimeout,
		abortWait: abortTimeout,
		stopCh:    make(chan struct{}),
		pub:       pub,
		lufs:      l,
		cutter:    c,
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
func reconcileMaxDeliveries(ctx context.Context, advStrm, jobsStrm jetstream.Stream, onExhausted func(*audio.AudioMeta)) error {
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
func handleMaxDeliveriesPayload(ctx context.Context, jobsStrm jetstream.Stream, data []byte, onExhausted func(*audio.AudioMeta)) bool {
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

	var j audio.Job
	if err := json.Unmarshal(raw.Data, &j); err != nil || j.Meta == nil {
		log.Printf("max deliveries advisory: malformed job %d: %v", adv.StreamSeq, err)
	} else {
		log.Printf("audio %s: exhausted max deliveries, marking failed", j.Meta.AudioID)
		onExhausted(j.Meta)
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
	// Чистая подписка на advisory — соединение закрывает её само через Close,
	// но явная автоочистка при завершении воркеров не помешает.
	p.wg.Add(1)
	go func() {
		<-p.stopCh
		_ = sub.Unsubscribe()
		p.wg.Done()
	}()
	return nil
}

// Submit публикует задачу в очередь без ожидания свободного воркера.
// Задача не принята — ответственность за meta остаётся на вызывающем.
func (p *Pool) Submit(j audio.Job) error {
	p.stopMu.Lock()
	if p.stopped {
		p.stopMu.Unlock()
		return ErrPoolStopped
	}
	p.stopMu.Unlock()
	return enqueue(context.Background(), p.js, p.subject, j)
}

// Stop прекращает приём задач и дожидается завершения уже взятых в пределах
// drainWait. Если какая-то задача не успела завершиться, отменяет её контекст
// (воркер вернёт сообщение в очередь через Nak без audio.failed) и ждёт
// уборки не дольше abortWait. Вызывается один раз.
func (p *Pool) Stop() {
	p.stop()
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

func (p *Pool) stop() {
	p.stopMu.Lock()
	defer p.stopMu.Unlock()
	if p.stopped {
		return
	}
	p.stopped = true
	close(p.stopCh)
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

// handle разбирает сообщение, обрабатывает и закрывает его ack'ом
// (в любом обычном исходе — фейл уже опубликован событием audio.failed),
// либо возвращает в очередь через Nak при прерывании по остановке сервиса.
func (p *Pool) handle(n int, msg jetstream.Msg) {
	var j audio.Job
	if err := json.Unmarshal(msg.Data(), &j); err != nil || j.Meta == nil {
		// Битое сообщение не имеет шансов — глушим навсегда.
		log.Printf("worker-%d: malformed job message: %v", n, err)
		if err := msg.Term(); err != nil {
			log.Printf("worker-%d: term: %v", n, err)
		}
		return
	}
	if p.process(n, j) {
		// Задача прервана из-за остановки сервиса — возвращаем в очередь сразу,
		// не публикуя audio.failed и не дожидаясь AckWait.
		if err := msg.Nak(); err != nil {
			log.Printf("worker-%d: nak: %v", n, err)
		} else if p.pub != nil && p.pub.Conn() != nil {
			if err := p.pub.Conn().FlushTimeout(ackTimeout); err != nil {
				log.Printf("worker-%d: flush nak: %v", n, err)
			}
		}
		return
	}
	// DoubleAck — аналог AckSync из legacy API: дожидаемся подтверждения
	// сервера, чтобы задача не ушла в ределивери, если сервис завершится
	// сразу после обработки.
	ctx, cancel := context.WithTimeout(context.Background(), ackTimeout)
	defer cancel()
	if err := msg.DoubleAck(ctx); err != nil {
		// Ределивери после отработанной задачи безвреден: события уже
		// опубликованы, повторная обработка перезапишет те же файлы.
		log.Printf("worker-%d: ack: %v", n, err)
	}
}

// process — конвейер одного аудио: скачивание исходника из S3 -> lufs -> пики
// -> нарезка -> выгрузка в S3 -> события в NATS. Любой шаг упал — audio.failed
// с кодом шага, временные каталоги в любом случае удаляются. Возвращает true,
// если обработка прервана остановкой пула (тогда audio.failed не шлём).
func (p *Pool) process(n int, j audio.Job) (interrupted bool) {
	meta := j.Meta
	if meta == nil {
		return false
	}

	// src — локальная копия исходника; пустая, пока не скачана.
	var src string

	// Паника в стороннем коде не должна убить воркер: defer объявлен до
	// любой работы, чтобы поймать падение в любом месте функции.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("worker-%d: recovered panic in audio %s: %v", n, meta.AudioID, r)
			if p.baseCtx.Err() == nil {
				p.fail(meta, audio.CodeInternalPanic, "unexpected panic during processing")
			}
		}
		// CleanupDir выполняется последним (LIFO): сначала чистит cutter
		// свои сегменты, потом общий временный каталог.
		audio_security.CleanupDir(src)
	}()

	// Привязываем к baseCtx пула: во время drainTimeout задача дорабатывает
	// штатно; при превышении drainTimeout Stop отменяет baseCtx, прерывая
	// скачивание из S3, ffmpeg и UploadHLS, чтобы вернуть задачу в очередь
	// через Nak.
	ctx, cancel := context.WithTimeout(p.baseCtx, jobTimeout)
	defer cancel()

	log.Printf("worker-%d: audio %s processing (room %s)", n, meta.AudioID, meta.RoomID)
	audio.Processing(p.pub, meta.RoomID, meta.AudioID, meta.UserID)

	// Исходник берём из S3, а не из /tmp контейнера, принявшего запрос:
	// задачу выполнит любой воркер и после любого рестарта.
	var err error
	if src, err = audio_security.TempFile(); err != nil {
		return p.failStep(n, meta, "source download", audio.CodeSourceDownloadFailed, fmt.Errorf("create temp file: %w", err))
	}
	if err = storage.DownloadRaw(ctx, p.store, meta.AudioID, src); err != nil {
		code := audio.CodeSourceDownloadFailed
		if errors.Is(err, storage.ErrNotFound) {
			code = audio.CodeSourceNotFound
		}
		return p.failStep(n, meta, "source download", code, err)
	}

	lufs, err := p.lufs.Check(ctx, src)
	if err != nil {
		return p.failStep(n, meta, "lufs check", audio.CodeLufsCheckFailed, err)
	}

	// Пики считаем по исходному файлу до нарезки: длительность уже известна
	// из ffprobe, а нарезка меняет только расположение сегментов.
	peaks, err := peak_generator.GeneratePeaks(ctx, src, meta.DurationSec, peak_generator.Buckets)
	if err != nil {
		return p.failStep(n, meta, "peaks generation", audio.CodePeaksFailed, err)
	}

	cut, err := p.cutter.Cut(ctx, src)
	if err != nil {
		return p.failStep(n, meta, "cut", audio.CodeCutFailed, err)
	}
	defer cut.Cleanup()

	res, err := storage.UploadHLS(ctx, p.store, "audios/"+meta.AudioID, cut)
	if err != nil {
		return p.failStep(n, meta, "s3 upload", audio.CodeS3UploadFailed, err)
	}

	audio.Ready(
		p.pub, meta.RoomID, meta.AudioID, meta.UserID,
		res.ManifestKey, meta.DurationSec, lufs, peaks,
	)
	log.Printf("worker-%d: audio %s audio.ready published prefix=%s files=%d segments=%d bytes=%d lufs=%.1f",
		n, meta.AudioID, res.Prefix, res.UploadedFiles, cut.SegmentCount, res.TotalBytes, lufs)
	return false
}

// failStep обрабатывает ошибку шага конвейера. Во время остановки сервиса
// задача прерывается (вернётся в очередь через Nak, без audio.failed) —
// возвращает true; иначе публикует audio.failed с кодом шага.
func (p *Pool) failStep(n int, meta *audio.AudioMeta, step string, code audio.ErrorCode, err error) bool {
	if p.baseCtx.Err() != nil {
		log.Printf("worker-%d: audio %s interrupted by shutdown at %s", n, meta.AudioID, step)
		return true
	}
	log.Printf("worker-%d: audio %s %s failed: %v", n, meta.AudioID, step, err)
	p.fail(meta, code, err.Error())
	return false
}

// fail публикует audio.failed с кодом этапа и текстом ошибки.
func (p *Pool) fail(meta *audio.AudioMeta, code audio.ErrorCode, message string) {
	audio.Failed(p.pub, meta.RoomID, meta.AudioID, meta.UserID, code, message)
}

func (p *Pool) failMaxDeliveries(meta *audio.AudioMeta) {
	p.fail(meta, audio.CodeMaxDeliveries, "job delivery attempts exhausted (worker crashed repeatedly)")
}
