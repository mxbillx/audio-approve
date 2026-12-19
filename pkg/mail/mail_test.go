package mail

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mxbillx/audio-approve/pkg/config"
)

func TestNew(t *testing.T) {
	cfg := config.MailConfig{
		Driver:    "http",
		APIURL:    "https://api.dashamail.com/v2",
		APIKey:    "key",
		FromEmail: "noreply@audioapprove.ru",
		FromName:  "AudioApprove",
	}

	t.Run("console", func(t *testing.T) {
		cfg.Driver = "console"
		s, err := New(cfg)
		if err != nil {
			t.Fatalf("New() error: %v", err)
		}
		if _, ok := s.(consoleSender); !ok {
			t.Errorf("New(console) = %T, want consoleSender", s)
		}
	})

	t.Run("http", func(t *testing.T) {
		cfg.Driver = "http"
		s, err := New(cfg)
		if err != nil {
			t.Fatalf("New() error: %v", err)
		}
		d, ok := s.(*dashamailSender)
		if !ok {
			t.Fatalf("New(http) = %T, want *dashamailSender", s)
		}
		if d.baseURL != cfg.APIURL || d.apiKey != cfg.APIKey || d.fromEmail != cfg.FromEmail || d.fromName != cfg.FromName {
			t.Errorf("client = %+v, want config values", d)
		}
	})

	t.Run("smtp", func(t *testing.T) {
		cfg.Driver = "smtp"
		cfg.SMTPHost = "smtp.dashamail.ru"
		cfg.SMTPPort = 465
		cfg.SMTPUser = "noreply@audioapprove.ru"
		cfg.SMTPPassword = "secret"
		s, err := New(cfg)
		if err != nil {
			t.Fatalf("New() error: %v", err)
		}
		d, ok := s.(*smtpSender)
		if !ok {
			t.Fatalf("New(smtp) = %T, want *smtpSender", s)
		}
		if d.host != cfg.SMTPHost || d.port != cfg.SMTPPort || d.user != cfg.SMTPUser ||
			d.password != cfg.SMTPPassword || d.fromEmail != cfg.FromEmail || d.fromName != cfg.FromName {
			t.Errorf("sender = %+v, want config values", d)
		}
	})

	t.Run("smtp требует HOST/USER/PASSWORD", func(t *testing.T) {
		cfg.Driver = "smtp"
		tests := []struct {
			name             string
			host, user, pass string
			wantErrContains  string
		}{
			{"без хоста", "", "u", "p", "MAIL_SMTP_HOST"},
			{"без юзера", "h", "", "p", "MAIL_SMTP_USER"},
			{"без пароля", "h", "u", "", "MAIL_SMTP_PASSWORD"},
			{"всё на месте", "h", "u", "p", ""},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cfg.SMTPHost, cfg.SMTPUser, cfg.SMTPPassword = tt.host, tt.user, tt.pass
				_, err := New(cfg)
				if tt.wantErrContains == "" {
					if err != nil {
						t.Errorf("New() error: %v, want nil", err)
					}
					return
				}
				if err == nil || !strings.Contains(err.Error(), tt.wantErrContains) {
					t.Errorf("New() error = %v, want containing %q", err, tt.wantErrContains)
				}
			})
		}
	})

	t.Run("неизвестный драйвер", func(t *testing.T) {
		cfg.Driver = "carrier-pigeon"
		if _, err := New(cfg); err == nil {
			t.Errorf("New(carrier-pigeon) error = nil, want error")
		}
	})

	t.Run("http без адреса API", func(t *testing.T) {
		cfg.Driver = "http"
		cfg.APIURL = ""
		if _, err := New(cfg); err == nil {
			t.Errorf("New(http, empty url) error = nil, want error")
		}
	})
}

func TestConsoleSenderLogsMessage(t *testing.T) {
	var buf strings.Builder
	log.SetOutput(&buf)
	defer log.SetOutput(nil)

	err := consoleSender{}.Send(context.Background(), Message{
		To:      "user@example.com",
		Subject: "Код входа",
		Text:    "Ваш код: 123456",
	})
	if err != nil {
		t.Fatalf("Send() error: %v", err)
	}
	for _, want := range []string{"user@example.com", "Код входа", "Ваш код: 123456"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("log does not contain %q:\n%s", want, buf.String())
		}
	}
}

// newDashaMailTestServer поднимает API-заглушку и запоминает последний запрос.
func newDashaMailTestServer(t *testing.T, status int, reply string) (s Sender, request func() (path, auth, contentType string, body sendRequest)) {
	t.Helper()

	var (
		gotPath, gotAuth, gotCT string
		gotBody                 sendRequest
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		gotPath, gotAuth, gotCT = r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type")
		json.Unmarshal(raw, &gotBody)
		w.WriteHeader(status)
		w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)

	s, err := New(config.MailConfig{
		Driver:    "http",
		APIURL:    srv.URL + "/v2",
		APIKey:    "test-key",
		FromEmail: "noreply@audioapprove.ru",
		FromName:  "AudioApprove",
	})
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}
	return s, func() (string, string, string, sendRequest) { return gotPath, gotAuth, gotCT, gotBody }
}

func TestDashaMailSend(t *testing.T) {
	const okReply = `{"response":{"msg":{"err_code":0,"text":"OK","type":"message"},"data":{"transaction_id":"abc"}}}`
	s, request := newDashaMailTestServer(t, http.StatusCreated, okReply)

	err := s.Send(context.Background(), Message{To: "user@example.com", Subject: "Код входа", Text: "Ваш код: 123456"})
	if err != nil {
		t.Fatalf("Send() error: %v", err)
	}

	path, auth, ct, body := request()
	if path != "/v2/transactional/messages" {
		t.Errorf("path = %q, want /v2/transactional/messages", path)
	}
	if auth != "Bearer test-key" {
		t.Errorf("Authorization = %q, want %q", auth, "Bearer test-key")
	}
	if ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	want := sendRequest{
		To:        "user@example.com",
		FromEmail: "noreply@audioapprove.ru",
		FromName:  "AudioApprove",
		Subject:   "Код входа",
		PlainText: "Ваш код: 123456",
		Headers:   unsubIgnoreHeaders,
	}
	if body != want {
		t.Errorf("body = %+v\nwant  %+v", body, want)
	}
}

func TestDashaMailSendHTML(t *testing.T) {
	const okReply = `{"response":{"msg":{"err_code":0},"data":{"transaction_id":"abc"}}}`
	s, request := newDashaMailTestServer(t, http.StatusOK, okReply)

	err := s.Send(context.Background(), Message{To: "user@example.com", Subject: "Hi", Text: "text", HTML: "<b>html</b>"})
	if err != nil {
		t.Fatalf("Send() error: %v", err)
	}
	if _, _, _, body := request(); body.Message != "<b>html</b>" {
		t.Errorf("message = %q, want %q", body.Message, "<b>html</b>")
	}
}

func TestDashaMailSendError(t *testing.T) {
	t.Run("ошибка API раскрывается кодом и текстом", func(t *testing.T) {
		s, _ := newDashaMailTestServer(t, http.StatusUnprocessableEntity, `{"error":{"code":6,"message":"Некорректный email-адрес"}}`)
		err := s.Send(context.Background(), Message{To: "user@example.com"})
		if err == nil {
			t.Fatal("Send() error = nil, want error")
		}
		for _, want := range []string{"422", "code 6", "Некорректный email-адрес"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not contain %q", err, want)
			}
		}
	})

	t.Run("не-JSON ответ описывается статусом", func(t *testing.T) {
		s, _ := newDashaMailTestServer(t, http.StatusInternalServerError, `<html>oops</html>`)
		err := s.Send(context.Background(), Message{To: "user@example.com"})
		if err == nil || !strings.Contains(err.Error(), "500 Internal Server Error") {
			t.Errorf("Send() error = %v, want status 500 in error", err)
		}
	})

	t.Run("недоступный API", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
		url := srv.URL
		srv.Close() // соединение отвергается сразу

		s, err := New(config.MailConfig{Driver: "http", APIURL: url, APIKey: "k"})
		if err != nil {
			t.Fatalf("New() error: %v", err)
		}
		if err := s.Send(context.Background(), Message{To: "user@example.com"}); err == nil {
			t.Errorf("Send() to closed server error = nil, want error")
		}
	})
}
