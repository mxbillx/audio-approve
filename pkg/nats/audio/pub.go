// Публикация событий аудио: функции-обёртки над общим nats.Publisher.
// Здесь же подключение со стримом событий audio — чтобы вызывающий код
// не знал про subjects и стримы.

package audio

import (
	"context"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/mxbillx/audio-approve/pkg/nats"
)

// ensureTimeout — потолок на создание стрима событий при подключении.
const ensureTimeout = 5 * time.Second

// Connect подключается к NATS (subject — EventsSubject) и гарантирует,
// что стрим событий audio (EventsStream) существует.
func Connect(url, token string) (*nats.Publisher, error) {
	pub, err := nats.Connect(url, token, EventsSubject)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), ensureTimeout)
	defer cancel()
	cfg := jetstream.StreamConfig{
		Name:     EventsStream,
		Subjects: []string{EventsSubject},
		Storage:  jetstream.FileStorage,
		// Событие, которое никто не прочёл за сутки, читать уже бессмысленно.
		MaxAge: 24 * time.Hour,
	}
	if err := pub.EnsureStream(ctx, cfg); err != nil {
		pub.Close()
		return nil, err
	}
	return pub, nil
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
