// Package mail — отправка писем монорепо: одноразовые коды входа,
// уведомления. Сервисы знают только Message и Sender; как именно уходит
// письмо, решает драйвер — console для разработки, smtp для любого
// SMTP-релея (обязательность своих переменных проверяет сам) и http
// для API DashaMail. Другой провайдер — это ещё один Sender и одна
// ветка в New, вызывающий код не меняется.
package mail

import (
	"context"
	"fmt"

	"github.com/mxbillx/audio-approve/pkg/config"
)

// Message — письмо получателю To. Text — обычный текст, HTML — необязательная
// версия для почтовых клиентов с вёрсткой.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

// Sender отправляет письмо. Реализации безопасны для конкурентного использования.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// New возвращает драйвер отправки по cfg.Driver: console, smtp или http.
func New(cfg config.MailConfig) (Sender, error) {
	switch cfg.Driver {
	case "console":
		return consoleSender{}, nil
	case "smtp":
		return newSMTP(cfg)
	case "http":
		return newDashaMail(cfg)
	default:
		return nil, fmt.Errorf("MAIL_DRIVER: unknown driver %q, want console, smtp or http", cfg.Driver)
	}
}
