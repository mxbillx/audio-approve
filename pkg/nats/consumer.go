// Durable pull-консьюмер для читателей событий: фича задаёт стрим, subject,
// имя и обработчик, цикл выборки и подтверждений — здесь.

package nats

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	natsio "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	// setupTimeout — потолок на создание консьюмера при подписке.
	setupTimeout = 10 * time.Second
	// fetchWait — потолок ожидания в Fetch: пустая очередь — норма, выходим
	// из ожидания, чтобы проверить stopCh.
	fetchWait = 2 * time.Second
	// consumerAckWait — сколько сервер ждёт подтверждения; с запасом к
	// handleTimeout, чтобы сообщение не ушло в ределивери во время обработки.
	consumerAckWait = 30 * time.Second
	// handleTimeout — потолок на обработку одного сообщения.
	handleTimeout = 10 * time.Second
	// nakDelay — пауза перед повторной доставкой сообщения, обработка
	// которого не удалась.
	nakDelay = 5 * time.Second
	// maxDeliver — потолок доставок одного сообщения: зависшая ошибка не
	// должна крутить его вечно.
	maxDeliver = 5
	// consumerInactive — консьюмер без fetch-активности столько времени
	// удаляется сервером (позицию хранит durable, при следующем старте
	// консьюмер пересоздаётся). Держим заметно больше окна рестарта.
	consumerInactive = 24 * time.Hour
	// retryPause — пауза между попытками Fetch после ошибки соединения.
	retryPause = time.Second
)

// ErrMalformed — сообщение невозможно обработать никогда (битый payload):
// его глушат, а не повторяют. Обработчик возвращает его через errors.Is.
var ErrMalformed = errors.New("malformed message")

// Handler обрабатывает одно сообщение: nil — подтвердить, ошибка — вернуть
// в очередь (повтор через nakDelay, всего не дольше maxDeliver),
// ErrMalformed — глушить навсегда.
type Handler func(ctx context.Context, data []byte) error

// Consumer — цикл чтения durable pull-консьюмера: по одному сообщению за раз.
type Consumer struct {
	name   string
	cons   jetstream.Consumer
	handle Handler
	stopCh chan struct{}
	wg     sync.WaitGroup
}

// Subscribe создаёт или обновляет durable-консьюмер stream по subject и
// запускает чтение в горутине. Durable фиксирует позицию: сообщения,
// пришедшие во время простоя сервиса, дочитаются при следующем старте —
// пока они живы в стриме.
func Subscribe(ctx context.Context, pub *Publisher, stream, subject, durable string, handle Handler) (*Consumer, error) {
	ctx, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()
	cons, err := pub.js.CreateOrUpdateConsumer(ctx, stream, jetstream.ConsumerConfig{
		Durable:           durable,
		FilterSubject:     subject,
		AckPolicy:         jetstream.AckExplicitPolicy,
		AckWait:           consumerAckWait,
		MaxDeliver:        maxDeliver,
		InactiveThreshold: consumerInactive,
	})
	if err != nil {
		return nil, fmt.Errorf("ensure consumer %s: %w", durable, err)
	}

	c := &Consumer{name: durable, cons: cons, handle: handle, stopCh: make(chan struct{})}
	c.wg.Add(1)
	go c.loop()
	return c, nil
}

// Stop прекращает выборку новых сообщений и ждёт завершения текущего.
// Вызывается один раз, до закрытия соединения.
func (c *Consumer) Stop() {
	close(c.stopCh)
	c.wg.Wait()
}

// loop забирает по одному сообщению, пока не придёт сигнал остановки.
func (c *Consumer) loop() {
	defer c.wg.Done()
	for {
		select {
		case <-c.stopCh:
			return
		default:
		}
		batch, err := c.cons.Fetch(1, jetstream.FetchMaxWait(fetchWait))
		if err != nil {
			c.pause("fetch", err)
			continue
		}
		for msg := range batch.Messages() {
			c.handleMsg(msg)
		}
		if err := batch.Error(); err != nil {
			c.pause("batch", err)
		}
	}
}

// handleMsg обрабатывает сообщение и закрывает его подтверждением.
func (c *Consumer) handleMsg(msg jetstream.Msg) {
	// Контекст не связан с остановкой сервиса: взятое сообщение должно
	// доработать и получить подтверждение до закрытия соединения.
	ctx, cancel := context.WithTimeout(context.Background(), handleTimeout)
	defer cancel()

	err := c.handle(ctx, msg.Data())
	switch {
	case err == nil:
		err = msg.Ack()
	case errors.Is(err, ErrMalformed):
		log.Printf("nats consumer %s: malformed message on %s: %v", c.name, msg.Subject(), err)
		err = msg.Term()
	default:
		log.Printf("nats consumer %s: handle %s: %v", c.name, msg.Subject(), err)
		err = msg.NakWithDelay(nakDelay)
	}
	if err != nil {
		log.Printf("nats consumer %s: ack: %v", c.name, err)
	}
}

// pause — пустая очередь (таймаут Fetch) не логируется; при разрыве
// соединения или отказе сервера клиент переподключается сам, а цикл
// делает паузу, чтобы не крутиться вхолостую на ошибках.
func (c *Consumer) pause(step string, err error) {
	if errors.Is(err, natsio.ErrTimeout) || errors.Is(err, jetstream.ErrNoMessages) {
		return
	}
	log.Printf("nats consumer %s: %s: %v", c.name, step, err)
	select {
	case <-c.stopCh:
	case <-time.After(retryPause):
	}
}
