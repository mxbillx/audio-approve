// JetStream-очередь задач: rooms публикует задачи в стрим AUDIO_JOBS,
// воркеры разбирают их pull-консьюмером с durable-консьюмером.
package workers

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/mxbillx/audio-approve/pkg/nats/audio"
)

const (
	// jobsDurable — durable-консьюмер; воркеры делят его конкурентно.
	jobsDurable = "transcoder-workers"
	// ackWait — сколько сервер ждёт ack. Должен быть заметно больше
	// jobTimeout, иначе сообщение уйдёт в ределивери прямо во время работы.
	ackWait = 5 * time.Minute
	// maxDeliver — потолок доставок одного сообщения: воркер, упавший
	// по OOM/SIGKILL на битом файле, не должен зациклить ределивери.
	// Дальше сообщение глушится, а audio.failed шлёт watcher advisory.
	maxDeliver = 2
	// fetchWait — потолок ожидания в cons.Fetch: пустая очередь — это
	// норма, выходим из ожидания, чтобы проверить stopCh.
	fetchWait = 2 * time.Second
	// inactiveThreshold — консьюмер без fetch-активности столько времени
	// удаляется сервером (при следующем запуске воркеры пересоздадут его).
	// Держим заметно больше AckWait и окна рестарта/деплоя.
	inactiveThreshold = 24 * time.Hour
	// jobsAdvisoryStream — JetStream-стрим для перехвата advisory-событий
	// об исчерпании MaxDeliver. Без него advisory публикуется в Core NATS
	// (fire-and-forget) и теряется, если transcoder в этот момент перезапускается.
	jobsAdvisoryStream = "AUDIO_JOBS_ADVISORY"
	// advisoryMaxMsgs — потолок размера стрима advisory: столько мёртвых
	// задач не скапливается и за сутки (MaxAge стрима).
	advisoryMaxMsgs = 1000
)

// advisoryMaxDeliveriesSubject — точный subject advisory-события об исчерпании
// MaxDeliver для нашего консьюмера (io.nats.jetstream.advisory.v1.max_deliver).
const advisoryMaxDeliveriesSubject = "$JS.EVENT.ADVISORY.CONSUMER.MAX_DELIVERIES." + audio.JobsStream + "." + jobsDurable

// consumerConfig — единое описание durable pull-консьюмера: без фильтра по
// subject, он получает все задачи стрима, воркер разводит их по subject.
func consumerConfig() jetstream.ConsumerConfig {
	return jetstream.ConsumerConfig{
		Durable:           jobsDurable,
		AckPolicy:         jetstream.AckExplicitPolicy,
		AckWait:           ackWait,
		MaxAckPending:     maxAckPending,
		MaxDeliver:        maxDeliver,
		InactiveThreshold: inactiveThreshold,
	}
}

// ensureConsumer создаёт durable pull-консьюмер с явным ack или обновляет
// параметры существующего: изменения применяются при каждом старте.
func ensureConsumer(ctx context.Context, js jetstream.JetStream) (jetstream.Consumer, error) {
	cfg := consumerConfig()
	// Consumer возвращает ErrConsumerNotFound, если консьюмера нет.
	_, err := js.Consumer(ctx, audio.JobsStream, jobsDurable)
	switch {
	case errors.Is(err, jetstream.ErrConsumerNotFound):
		cons, err := js.CreateConsumer(ctx, audio.JobsStream, cfg)
		if err != nil {
			return nil, fmt.Errorf("add consumer %s: %w", jobsDurable, err)
		}
		return cons, nil
	case err != nil:
		return nil, fmt.Errorf("consumer info %s: %w", jobsDurable, err)
	}
	cons, err := js.UpdateConsumer(ctx, audio.JobsStream, cfg)
	if err != nil {
		return nil, fmt.Errorf("update consumer %s: %w", jobsDurable, err)
	}
	return cons, nil
}

// advisoryStreamConfig — конфигурация JetStream-стрима, сохраняющего на диск
// advisory-события об исчерпании MaxDeliver (переживает простой и рестарт сервиса).
func advisoryStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:     jobsAdvisoryStream,
		Subjects: []string{advisoryMaxDeliveriesSubject},
		Storage:  jetstream.FileStorage,
		MaxAge:   audio.JobsMaxAge,
		MaxMsgs:  advisoryMaxMsgs,
	}
}

// ensureAdvisoryStream создаёт или обновляет стрим для надёжного перехвата
// advisory об исчерпании MaxDeliver.
func ensureAdvisoryStream(ctx context.Context, js jetstream.JetStream) (jetstream.Stream, error) {
	strm, err := js.CreateOrUpdateStream(ctx, advisoryStreamConfig())
	if err != nil {
		return nil, fmt.Errorf("ensure advisory stream %s: %w", jobsAdvisoryStream, err)
	}
	return strm, nil
}
