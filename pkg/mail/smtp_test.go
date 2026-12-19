package mail

import (
	"strings"
	"testing"
)

// TestBuildMessage проверяет сборку RFC 5322 письма для SMTP: заголовки,
// кодировку кириллицы в Subject и multipart при наличии HTML.
func TestBuildMessage(t *testing.T) {
	const (
		fromEmail = "noreply@audioapprove.ru"
		fromName  = "AudioApprove"
	)

	t.Run("только текст", func(t *testing.T) {
		msg := string(buildMessage(fromEmail, fromName, Message{
			To:      "user@example.com",
			Subject: "Код входа",
			Text:    "Ваш код: 123456",
		}))
		for _, want := range []string{
			`From: "AudioApprove" <noreply@audioapprove.ru>` + "\r\n",
			"To: <user@example.com>\r\n",
			"Subject: =?utf-8?", // кириллица кодируется по RFC 2047
			"MIME-Version: 1.0\r\n",
			"Content-Type: text/plain; charset=utf-8\r\n",
			"\r\nВаш код: 123456\r\n",
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("message does not contain %q:\n%q", want, msg)
			}
		}
	})

	t.Run("с HTML — multipart/alternative", func(t *testing.T) {
		msg := string(buildMessage(fromEmail, fromName, Message{
			To: "user@example.com", Subject: "s", Text: "text", HTML: "<b>html</b>",
		}))
		for _, want := range []string{
			`Content-Type: multipart/alternative; boundary="av-`,
			"Content-Type: text/plain; charset=utf-8",
			"Content-Type: text/html; charset=utf-8",
			"\r\ntext\r\n",
			"\r\n<b>html</b>\r\n",
		} {
			if !strings.Contains(msg, want) {
				t.Errorf("message does not contain %q:\n%q", want, msg)
			}
		}
	})
}

// TestNewSMTPAuth проверяет выбор SASL-механизма по списку из EHLO;
// без LOGIN и PLAIN берётся LOGIN по умолчанию (релеи, не рекламирующие
// AUTH, часто принимают его).
func TestNewSMTPAuth(t *testing.T) {
	tests := []struct {
		name     string
		mechs    string
		wantMech string
	}{
		{"LOGIN+PLAIN → LOGIN (приоритет)", "LOGIN PLAIN", "LOGIN"},
		{"только LOGIN", "LOGIN", "LOGIN"},
		{"только PLAIN", "PLAIN", "PLAIN"},
		{"регистр не важен", "plain login", "LOGIN"},
		{"старый синтаксис AUTH= — Extension разворачивает", "PLAIN CRAM-MD5", "PLAIN"},
		{"ничего подходящего → LOGIN по умолчанию", "CRAM-MD5", "LOGIN"},
		{"AUTH не объявлен → LOGIN по умолчанию", "", "LOGIN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newSMTPAuth(tt.mechs, "user", "pass")
			mech, _, err := a.Start(nil)
			if err != nil {
				t.Fatalf("Start() error: %v", err)
			}
			if mech != tt.wantMech {
				t.Errorf("mechanism = %q, want %q", mech, tt.wantMech)
			}
		})
	}
}

// TestPlainAuth проверяет PLAIN: initial-response, вежливое завершение
// (more=false) и двухшаговый вариант — релей без поддержки initial-response
// отвечает 334, креды уходят ответом на челлендж; второй челлендж — ошибка.
func TestPlainAuth(t *testing.T) {
	const creds = "\x00user\x00pass"

	t.Run("одношаговый с initial-response", func(t *testing.T) {
		a := &plainAuth{user: "user", password: "pass"}
		mech, resp, err := a.Start(nil)
		if err != nil || mech != "PLAIN" || string(resp) != creds {
			t.Fatalf("Start() = %q, %q, %v", mech, resp, err)
		}
		resp, err = a.Next(nil, false)
		if resp != nil || err != nil {
			t.Errorf("Next(more=false) = %q, %v, want nil, nil", resp, err)
		}
	})

	t.Run("двухшаговый: 334 на initial-response", func(t *testing.T) {
		a := &plainAuth{user: "user", password: "pass"}
		a.Start(nil)
		resp, err := a.Next(nil, true)
		if err != nil || string(resp) != creds {
			t.Errorf("1st challenge: Next() = %q, %v, want creds", resp, err)
		}
		if _, err := a.Next(nil, true); err == nil {
			t.Errorf("2nd challenge: Next() error = nil, want error")
		}
	})
}

// TestLoginAuth проверяет LOGIN-диалог: первый челлендж — логин,
// второй — пароль, третий — ошибка; завершение обмена (more=false)
// проходит штатно с nil, nil.
func TestLoginAuth(t *testing.T) {
	a := &loginAuth{user: "noreply@audioapprove.ru", password: "secret"}

	mech, resp, err := a.Start(nil)
	if err != nil || mech != "LOGIN" || resp != nil {
		t.Fatalf("Start() = %q, %q, %v, want LOGIN, empty, nil", mech, resp, err)
	}

	resp, err = a.Next(nil, true)
	if err != nil || string(resp) != "noreply@audioapprove.ru" {
		t.Errorf("1st challenge: Next() = %q, %v, want user", resp, err)
	}
	resp, err = a.Next(nil, true)
	if err != nil || string(resp) != "secret" {
		t.Errorf("2nd challenge: Next() = %q, %v, want password", resp, err)
	}
	resp, err = a.Next(nil, false)
	if resp != nil || err != nil {
		t.Errorf("Next(more=false) = %q, %v, want nil, nil", resp, err)
	}
	if _, err := a.Next(nil, true); err == nil {
		t.Errorf("3rd challenge: Next() error = nil, want error")
	}
}
