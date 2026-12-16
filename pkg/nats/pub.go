// Package nats — общий механизм публикации в NATS JetStream: соединение,
// публикация payload-ов, создание стримов. Топики, события и функции
// публикации конкретных фич лежат в подпакетах (например pkg/nats/audio).
package nats

import (
	"context"
	"encoding/json"
	"errors"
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
// Переподключение — на совести клиента (бесконечные ретраи), публикация
// при разрыве вернёт ошибку. Стрим под subject создаёт сама фича
// (EnsureStream), поэтому здесь нет знаний ни об одном топике.
func Connect(url, token, subject string) (*Publisher, error) {
	if url == "" || subject == "" {
		return nil, errors.New("nats config is incomplete: url and subject are required")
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

// Close дожидается отправки неотправленного и закрывает соединение.
// Вызывается один раз при остановке сервиса — после pool.Stop().
func (p *Publisher) Close() {
	p.conn.Drain()
}

// Publish — единая точка отправки. Публикуем через JetStream: ждём ack
// сервера, payload переживает рестарт NATS. Сообщение — уведомление, а не
// команда: ошибка публикации не должна валить обработку, пишем в лог.
func (p *Publisher) Publish(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		log.Printf("nats: marshal %+v: %v", v, err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()
	if _, err := p.js.Publish(ctx, p.subject, data); err != nil {
		log.Printf("nats: publish to %s: %v", p.subject, err)
	}
}
