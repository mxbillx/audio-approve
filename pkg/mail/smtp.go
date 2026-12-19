package mail

// Драйвер MAIL_DRIVER=smtp — отправка через любой SMTP-релей
// (DashaMail тоже умеет: https://dashamail.ru/smtp). Шифрование
// обязательно: 465 — TLS сразу (implicit), любой другой порт — STARTTLS;
// открытый канал не поддерживаем, пароль по нему не передаём.
// Специфичные служебные заголовки релея (у DashaMail — DM-*) при
// необходимости добавляются в buildMessage.

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/mxbillx/audio-approve/pkg/config"
	"github.com/mxbillx/audio-approve/pkg/uuid"
)

// smtpSender — клиент SMTP-релея.
type smtpSender struct {
	host      string
	port      int
	user      string
	password  string
	fromEmail string
	fromName  string
}

// newSMTP создаёт драйвер и проверяет его переменные: их обязательность
// знает только этот драйвер, глобальный конфиг требовать их не может.
func newSMTP(cfg config.MailConfig) (Sender, error) {
	var missing []string
	if cfg.SMTPHost == "" {
		missing = append(missing, "MAIL_SMTP_HOST")
	}
	if cfg.SMTPUser == "" {
		missing = append(missing, "MAIL_SMTP_USER")
	}
	if cfg.SMTPPassword == "" {
		missing = append(missing, "MAIL_SMTP_PASSWORD")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("mail: %s required for driver smtp", strings.Join(missing, ", "))
	}
	return &smtpSender{
		host:      cfg.SMTPHost,
		port:      cfg.SMTPPort,
		user:      cfg.SMTPUser,
		password:  cfg.SMTPPassword,
		fromEmail: cfg.FromEmail,
		fromName:  cfg.FromName,
	}, nil
}

// Send отправляет письмо одной SMTP-сессией: connect → (STARTTLS) → AUTH →
// DATA → QUIT. sendTimeout — потолок всей сессии или дедлайн ctx, если он
// раньше; оба покрывают каждый обмен диалога через SetDeadline.
func (s *smtpSender) Send(ctx context.Context, m Message) error {
	conn, err := s.dial()
	if err != nil {
		return fmt.Errorf("smtp: %w", err)
	}
	defer conn.Close()

	deadline := time.Now().Add(sendTimeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("smtp: set deadline: %w", err)
	}

	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("smtp: greeting %s: %w", s.addr(), err)
	}
	defer c.Close()

	// На 465 TLS уже установлен при dial, на остальных — обязателен STARTTLS.
	if s.port != smtpTLSPort {
		if err := c.StartTLS(&tls.Config{ServerName: s.host}); err != nil {
			return fmt.Errorf("smtp: STARTTLS %s: %w", s.addr(), err)
		}
	}
	// Механизм выбираем из объявленного релеем в EHLO: StartTLS внутри сам
	// пере-EHLO'ится, поэтому на не-465 портах список здесь уже зашифрованный.
	_, mechs := c.Extension("AUTH")
	if err := c.Auth(newSMTPAuth(mechs, s.user, s.password)); err != nil {
		return fmt.Errorf("smtp: auth %s: %w", s.host, err)
	}
	if err := c.Mail(s.fromEmail); err != nil {
		return fmt.Errorf("smtp: MAIL FROM: %w", err)
	}
	if err := c.Rcpt(m.To); err != nil {
		return fmt.Errorf("smtp: RCPT TO %s: %w", m.To, err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("smtp: DATA %s: %w", m.To, err)
	}
	if _, err := w.Write(buildMessage(s.fromEmail, s.fromName, m)); err != nil {
		return fmt.Errorf("smtp: write message: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("smtp: end message: %w", err)
	}
	return c.Quit()
}

// smtpTLSPort — единственный порт implicit TLS; на остальных требуем STARTTLS.
const smtpTLSPort = 465

// plainAuth — механизм PLAIN. smtp.PlainAuth не подходит: он проверяет
// внутренний флаг TLS клиента, который выставляет только StartTLS, и на
// порту 465 отказался бы слать пароль поверх уже зашифрованного соединения.
// TLS мы гарантируем сами в dial/StartTLS, поэтому проверка не нужна.
// Умеет и двухшаговый вариант: если релей ответил 334 на initial-response
// (не поддерживает его), креды уходят ответом на челлендж; повторный
// челлендж после отправки — уже ошибка.
type plainAuth struct {
	user, password string
	sent           bool
}

func (a *plainAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", a.credentials(), nil
}

func (a *plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil // обмен завершён (235)
	}
	if a.sent {
		return nil, errors.New("smtp: unexpected second PLAIN challenge")
	}
	a.sent = true
	return a.credentials(), nil
}

func (a *plainAuth) credentials() []byte {
	return []byte("\x00" + a.user + "\x00" + a.password)
}

// newSMTPAuth выбирает SASL-механизм из объявленных релеем в EHLO.
// LOGIN в приоритете: у части релеев PLAIN с initial-response кривой —
// релей отвечает 334 («продолжай») вместо 235, живой кейс —
// smtps.dashasender.ru; LOGIN работает челленджами везде. Если релей
// не объявил ни того ни другого (в т.ч. пустой EHLO) — пробуем LOGIN
// как самый толерантный: некоторые релеи принимают его, не рекламируя.
func newSMTPAuth(mechs, user, password string) smtp.Auth {
	have := func(m string) bool {
		for _, f := range strings.Fields(mechs) {
			if strings.EqualFold(f, m) {
				return true
			}
		}
		return false
	}
	switch {
	case have("LOGIN"), !have("PLAIN"):
		return &loginAuth{user: user, password: password}
	default:
		return &plainAuth{user: user, password: password}
	}
}

// loginAuth — механизм LOGIN: релей присылает два челленджа
// (сначала логин, потом пароль), отвечаем значениями по порядку.
type loginAuth struct {
	user, password string
	challenge      int
}

func (*loginAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *loginAuth) Next(_ []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil // обмен завершён (235)
	}
	a.challenge++
	switch a.challenge {
	case 1:
		return []byte(a.user), nil
	case 2:
		return []byte(a.password), nil
	default:
		return nil, errors.New("smtp: too many AUTH LOGIN challenges")
	}
}

// dial открывает соединение: 465 — TLS сразу, иначе TCP + STARTTLS в Send.
func (s *smtpSender) dial() (net.Conn, error) {
	dialer := &net.Dialer{Timeout: sendTimeout}
	if s.port == smtpTLSPort {
		return tls.DialWithDialer(dialer, "tcp", s.addr(), &tls.Config{ServerName: s.host})
	}
	return dialer.Dial("tcp", s.addr())
}

func (s *smtpSender) addr() string {
	return net.JoinHostPort(s.host, strconv.Itoa(s.port))
}

// buildMessage собирает письмо по RFC 5322: заголовки + текст, при наличии
// HTML — multipart/alternative (клиент без HTML покажет текстовую часть).
// Кириллица в Subject и имени отправителя кодируется по RFC 2047.
// Message-ID и Return-Path не ставим — их заполняет релей.
func buildMessage(fromEmail, fromName string, m Message) []byte {
	var b strings.Builder
	b.WriteString("From: ")
	b.WriteString((&mail.Address{Name: fromName, Address: fromEmail}).String())
	b.WriteString("\r\n")
	b.WriteString("To: ")
	b.WriteString((&mail.Address{Address: m.To}).String())
	b.WriteString("\r\n")
	b.WriteString("Subject: ")
	b.WriteString(mime.QEncoding.Encode("utf-8", m.Subject))
	b.WriteString("\r\n")
	b.WriteString("Date: ")
	b.WriteString(time.Now().Format(time.RFC1123Z))
	b.WriteString("\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")

	if m.HTML == "" {
		writeMimePart(&b, "", "text/plain", m.Text)
		return []byte(b.String())
	}
	boundary := "av-" + strings.ReplaceAll(uuid.NewV4(), "-", "")
	b.WriteString("Content-Type: multipart/alternative; boundary=\"")
	b.WriteString(boundary)
	b.WriteString("\"\r\n\r\n")
	writeMimePart(&b, boundary, "text/plain", m.Text)
	writeMimePart(&b, boundary, "text/html", m.HTML)
	b.WriteString("--")
	b.WriteString(boundary)
	b.WriteString("--\r\n")
	return []byte(b.String())
}

// writeMimePart пишет одну часть письма; boundary пуст для письма без HTML.
func writeMimePart(b *strings.Builder, boundary, contentType, body string) {
	if boundary != "" {
		b.WriteString("--")
		b.WriteString(boundary)
		b.WriteString("\r\n")
	}
	b.WriteString("Content-Type: ")
	b.WriteString(contentType)
	b.WriteString("; charset=utf-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(body)
	b.WriteString("\r\n")
}
