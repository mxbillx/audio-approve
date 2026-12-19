package mail

// Драйвер MAIL_DRIVER=http — транзакционные письма через REST API v2
// DashaMail (https://dashamail.ru/api/transactional/): письмо ставится в
// очередь отправки, доставка происходит асинхронно.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/mxbillx/audio-approve/pkg/config"
)

const (
	// sendPath — метод отправки относительно базового адреса API.
	sendPath = "/transactional/messages"
	// sendTimeout — потолок одного запроса к API: send-code ждёт ответа.
	sendTimeout = 10 * time.Second
	// errorBodyLimit — сколько байт тела ошибки читать, чтобы объяснить отказ.
	errorBodyLimit = 1 << 10
)

// unsubIgnoreHeaders — заголовки письма JSON-строкой. Коды входа и
// уведомления — служебные письма: они обязаны дойти и адресату, который
// отписался от рассылок; без этого заголовка DashaMail такие письма молча
// отбрасывает.
const unsubIgnoreHeaders = `{"X-Dashamail-Unsub-Ignore":"1"}`

// dashamailSender — клиент REST API DashaMail.
type dashamailSender struct {
	baseURL   string
	apiKey    string
	fromEmail string
	fromName  string
	client    *http.Client
}

// newDashaMail создаёт клиента; cfg.APIURL — базовый адрес API,
// например https://api.dashamail.com/v2.
func newDashaMail(cfg config.MailConfig) (Sender, error) {
	if cfg.APIURL == "" || cfg.APIKey == "" {
		return nil, errors.New("mail: MAIL_API_URL and MAIL_API_KEY are required for driver http")
	}
	return &dashamailSender{
		baseURL:   cfg.APIURL,
		apiKey:    cfg.APIKey,
		fromEmail: cfg.FromEmail,
		fromName:  cfg.FromName,
		client:    &http.Client{Timeout: sendTimeout},
	}, nil
}

// sendRequest — тело POST /transactional/messages.
type sendRequest struct {
	To        string `json:"to"`
	FromEmail string `json:"from_email"`
	FromName  string `json:"from_name"`
	Subject   string `json:"subject"`
	Message   string `json:"message,omitempty"`    // HTML-версия
	PlainText string `json:"plain_text,omitempty"` // текстовая версия
	Headers   string `json:"headers"`
}

// Send ставит письмо в очередь отправки и сразу возвращается: успех —
// любой статус меньше 400, иначе API отвечает {"error":{"code","message"}},
// где code точнее HTTP-статуса.
func (d *dashamailSender) Send(ctx context.Context, m Message) error {
	body, err := json.Marshal(sendRequest{
		To:        m.To,
		FromEmail: d.fromEmail,
		FromName:  d.fromName,
		Subject:   m.Subject,
		Message:   m.HTML,
		PlainText: m.Text,
		Headers:   unsubIgnoreHeaders,
	})
	if err != nil {
		return fmt.Errorf("dashamail: encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.baseURL+sendPath, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("dashamail: create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+d.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("dashamail: send to %s: %w", m.To, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusBadRequest {
		return nil
	}
	return fmt.Errorf("dashamail: send to %s: %w", m.To, apiError(resp))
}

// apiError читает тело ошибки API; не-JSON ответ описывает одним статусом.
func apiError(resp *http.Response) error {
	var e struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, errorBodyLimit))
	if err := json.Unmarshal(raw, &e); err != nil {
		return fmt.Errorf("%s", resp.Status)
	}
	return fmt.Errorf("%s (code %d): %s", resp.Status, e.Error.Code, e.Error.Message)
}
