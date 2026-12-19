package mail

import (
	"context"
	"log"
)

// consoleSender пишет письмо в лог вместо отправки: коды входа видны в
// docker logs, лимиты почтового API не тратятся.
type consoleSender struct{}

func (consoleSender) Send(_ context.Context, m Message) error {
	log.Printf("mail: to=%s subject=%q\n%s", m.To, m.Subject, m.Text)
	return nil
}
