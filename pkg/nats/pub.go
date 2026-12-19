// Package nats — общий механизм работы с NATS JetStream: соединение,
// публикация уведомлений и задач, создание стримов и durable pull-консьюмеры.
// Subjects, события и задачи конкретных фич лежат в подпакетах
// (например pkg/nats/audio).
package nats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	connectTimeout = 5 * time.Second
	publishTimeout = 5 * time.Second
)

// Publisher — обёртка над nats.Conn + JetStream. Один экземпляр на сервис,
// безопасен для конкурентного использования.
type Publisher struct {
	conn    *nats.Conn
	subject string
	js      jetstream.JetStream
}

// Connect устанавливает соединение и JetStream-контекст. token — токен
// авторизации NATS (--auth); пустая строка — подключение без авторизации.
// subject — топик уведомлений фичи (см. Publish); пусто — соединение только
// для задач и консьюмеров, они работают с любыми subjects через те же
// соединение и JetStream.
// Переподключение — на совести клиента (бесконечные ретраи), публикация
// при разрыве вернёт ошибку. Стримы под subjects создаёт сама фича
// (EnsureStream), поэтому здесь нет знаний ни об одном топике.
func Connect(url, token, subject string) (*Publisher, error) {
	if url == "" {
		return nil, errors.New("nats config is incomplete: url is required")
	}
	opts := []nats.Option{
		nats.Timeout(connectTimeout),
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),
	}
	if token != "" {
		opts = append(opts, nats.Token(token))
	}
	conn, err := nats.Connect(url, opts...)
	if err != nil {
		return nil, err
	}
	// Новый JetStream API (вместо legacy nats.JetStreamContext): корректно
	// переживает реконнекты и пересоздание консьюмеров.
	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}
	return &Publisher{conn: conn, subject: subject, js: js}, nil
}

// EnsureStream создаёт stream по переданной конфигурации, если его ещё
// нет (CreateOrUpdate идемпотентен). Стрим с тем же именем, но другим
// subject — конфликт конфигурации, ошибку не глушим.
func (p *Publisher) EnsureStream(ctx context.Context, cfg jetstream.StreamConfig) error {
	_, err := p.js.CreateOrUpdateStream(ctx, cfg)
	return err
}

// Conn отдаёт чистое соединение для подписок вне стримов
// (advisory-события). JetStream отдаёт общий JetStream: им пользуется,
// например, пул воркеров для очереди задач.
func (p *Publisher) Conn() *nats.Conn {
	return p.conn
}

func (p *Publisher) JetStream() jetstream.JetStream {
	return p.js
}

// Close дожидается отправки неотправленного (в т.ч. подтверждений
// консьюмеров) и закрывает соединение. Вызывается один раз при остановке
// сервиса — после того, как воркеры и консьюмеры закончили работу.
func (p *Publisher) Close() {
	p.conn.Drain()
}

// PublishTo публикует v в subject и ждёт ack сервера: payload переживает
// рестарт NATS. Так уходят задачи (команды) — их нельзя молча потерять,
// поэтому ошибка возвращается вызывающему.
func (p *Publisher) PublishTo(ctx context.Context, subject string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("marshal %+v: %w", v, err)
	}
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()
	if _, err := p.js.Publish(ctx, subject, data); err != nil {
		return fmt.Errorf("publish to %s: %w", subject, err)
	}
	return nil
}

// Publish — уведомление в subject подключения (его задаёт фича в Connect).
// Сообщение — уведомление, а не команда: ошибка публикации не должна валить
// обработку, пишем в лог.
func (p *Publisher) Publish(v any) {
	if err := p.PublishTo(context.Background(), p.subject, v); err != nil {
		log.Printf("nats: %v", err)
	}
}
