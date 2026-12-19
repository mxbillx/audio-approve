// Публикация событий и задач аудио: функции-обёртки над общим nats.Publisher.
// Здесь же стримы домена — события (AUDIO_EVENTS) и очередь задач (AUDIO_JOBS), —
// чтобы вызывающий код не знал про subjects и конфигурацию стримов.

package audio

import (
	"context"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/mxbillx/audio-approve/pkg/nats"
)

// ensureTimeout — потолок на создание стрима при подключении.
const ensureTimeout = 5 * time.Second

// JobsMaxAge — сколько невзятая задача живёт в стриме (MaxAge). Используется
// и воркерами для очистки временных каталогов: задача старше этого срока
// мертва, её временные файлы — тоже.
const JobsMaxAge = time.Hour

// jobsMaxMsgs — жёсткий потолок размера очереди: защита диска от
// переполнения при недоступных воркерах. Излишек отбрасывается
// с наиболее старых сообщений.
const jobsMaxMsgs = 1000

// Connect подключается к NATS (subject — EventsSubject) и гарантирует,
// что стрим событий audio (EventsStream) существует.
func Connect(url, token string) (*nats.Publisher, error) {
	pub, err := nats.Connect(url, token, EventsSubject)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), ensureTimeout)
	defer cancel()
	if err := pub.EnsureStream(ctx, EventsStreamConfig()); err != nil {
		pub.Close()
		return nil, err
	}
	return pub, nil
}

// EventsStreamConfig — конфигурация стрима событий аудио.
func EventsStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:     EventsStream,
		Subjects: []string{EventsSubject},
		Storage:  jetstream.FileStorage,
		// Событие, которое никто не прочёл за сутки, читать уже бессмысленно.
		MaxAge: 24 * time.Hour,
	}
}

// EnsureEventsStream создаёт стрим событий или приводит существующий
// к текущей конфигурации. Нужен читателям событий до первой публикации:
// консьюмер нельзя создать на отсутствующем стриме.
func EnsureEventsStream(ctx context.Context, pub *nats.Publisher) error {
	return pub.EnsureStream(ctx, EventsStreamConfig())
}

// JobsStreamConfig — конфигурация стрима очереди задач: единое описание
// и для rooms (создаёт стрим, чтобы ставить задачи), и для transcoder
// (создаёт его же, чтобы разбирать) — конфигурация не расходится.
func JobsStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:      JobsStream,
		Subjects:  []string{JobsSubject},
		Storage:   jetstream.FileStorage,
		Retention: jetstream.WorkQueuePolicy,
		// Невзятая задача старше часа мертва: результат уже никто не ждёт.
		// Исходник при этом остаётся в S3 (audio-original/).
		MaxAge:  JobsMaxAge,
		MaxMsgs: jobsMaxMsgs,
	}
}

// EnsureJobsStream создаёт стрим очереди или приводит существующий
// к текущей конфигурации: изменения применяются при каждом старте.
func EnsureJobsStream(ctx context.Context, pub *nats.Publisher) error {
	return pub.EnsureStream(ctx, JobsStreamConfig())
}

// PublishTranscode ставит задачу на нарезку и ждёт ack сервера.
func PublishTranscode(ctx context.Context, pub *nats.Publisher, job TranscodeJob) error {
	return pub.PublishTo(ctx, TranscodeJobsSubject, job)
}

// PublishFileDelete ставит задачу на удаление файлов и ждёт ack сервера.
func PublishFileDelete(ctx context.Context, pub *nats.Publisher, job FileDeleteJob) error {
	return pub.PublishTo(ctx, FileDeleteJobsSubject, job)
}

// Processing — обработка аудио началась.
func Processing(pub *nats.Publisher, roomID, audioID, userID string) {
	pub.Publish(AudioProcessing{
		Event:     EventAudioProcessing,
		RoomID:    roomID,
		AudioID:   audioID,
		UserID:    userID,
		Timestamp: time.Now().UTC(),
	})
}

// Ready — аудио обработан и доступен в S3. peaks — массив пиков
// (пустой слайс, если пики не считались).
func Ready(pub *nats.Publisher, roomID, audioID, userID, manifestKey string, durationSec, lufs float64, peaks []float32) {
	if peaks == nil {
		peaks = []float32{}
	}
	ready := AudioReady{
		Event:       EventAudioReady,
		RoomID:      roomID,
		AudioID:     audioID,
		UserID:      userID,
		ManifestKey: manifestKey,
		DurationSec: durationSec,
		Lufs:        lufs,
		Peaks:       []float64{}, // заполнится ниже, если peaks передан
		Timestamp:   time.Now().UTC(),
	}
	if len(peaks) > 0 {
		ready.Peaks = make([]float64, len(peaks))
		for i, p := range peaks {
			ready.Peaks[i] = float64(p)
		}
	}
	pub.Publish(ready)
}

// Failed — обработка аудио не удалась. errorCode называет этап, на котором
// задача сломалась (см. константы ErrorCode).
func Failed(pub *nats.Publisher, roomID, audioID, userID string, errorCode ErrorCode, errorMessage string) {
	pub.Publish(AudioFailed{
		Event:        EventAudioFailed,
		RoomID:       roomID,
		AudioID:      audioID,
		UserID:       userID,
		ErrorCode:    errorCode,
		ErrorMessage: errorMessage,
		Timestamp:    time.Now().UTC(),
	})
}
