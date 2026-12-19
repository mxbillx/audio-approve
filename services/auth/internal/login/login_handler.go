package login

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/mxbillx/audio-approve/pkg/mail"
	"github.com/mxbillx/audio-approve/services/auth/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/auth/internal/session"
	"github.com/mxbillx/audio-approve/services/auth/internal/user"
)

// Handler — эндпоинты фичи: POST /auth/send-code и POST /auth/verify-code.
// Оба публичные: пользователь ещё не вошёл.
type Handler struct {
	codes    *Repository
	users    *user.Repository
	sessions *session.Service
	mailer   mail.Sender
}

func NewHandler(codes *Repository, users *user.Repository, sessions *session.Service, mailer mail.Sender) *Handler {
	return &Handler{codes: codes, users: users, sessions: sessions, mailer: mailer}
}

// Register добавляет маршруты фичи в mux.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /auth/send-code", h.sendCode)
	mux.HandleFunc("POST /auth/verify-code", h.verifyCode)
}

// sendCodeRequest, sendCodeResponse — запрос и ответ POST /auth/send-code.
type (
	sendCodeRequest struct {
		Email string `json:"email"`
	}
	sendCodeResponse struct {
		ExpiresIn   int `json:"expires_in"`   // сколько секунд действует код
		ResendAfter int `json:"resend_after"` // через сколько секунд можно запросить новый
	}
)

// sendCode: проверка email -> кулдаун -> новый код в Redis -> письмо.
// Ответ 200 одинаков для существующего и нового адреса: иначе по ответу
// можно узнать, у каких почт есть аккаунт. Пользователь создаётся позже,
// при верном коде.
func (h *Handler) sendCode(w http.ResponseWriter, r *http.Request) {
	var req sendCodeRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	email, err := user.NormalizeEmail(req.Email)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid_email")
		return
	}

	// Кулдаун берём до генерации и отправки: не чаще одного письма в минуту
	// на адрес, иначе можно выжечь лимиты почтового API.
	allowed, err := h.codes.StartCooldown(r.Context(), email)
	if err != nil {
		h.fail(w, r, fmt.Errorf("start cooldown %s: %w", email, err))
		return
	}
	if !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(int(CooldownTTL.Seconds())))
		httputil.Error(w, http.StatusTooManyRequests, "cooldown")
		return
	}

	if err := h.deliverCode(r, email); err != nil {
		// Код не дошёл — запись и кулдаун не нужны: иначе клиент будет минуту
		// ждать возможности повторить.
		if resetErr := h.codes.Reset(r.Context(), email); resetErr != nil {
			log.Printf("send-code: reset %s: %v", email, resetErr)
		}
		log.Printf("send-code: %v", err)
		httputil.Error(w, http.StatusServiceUnavailable, "service_unavailable")
		return
	}

	httputil.JSON(w, http.StatusOK, sendCodeResponse{
		ExpiresIn:   int(CodeTTL.Seconds()),
		ResendAfter: int(CooldownTTL.Seconds()),
	})
}

// deliverCode генерирует код, сохраняет его хеш и отправляет письмо.
// Ошибка на любом шаге делает отправку несостоявшейся.
func (h *Handler) deliverCode(r *http.Request, email string) error {
	code, err := newCode()
	if err != nil {
		return err
	}
	if err := h.codes.SaveCode(r.Context(), email, code); err != nil {
		return err
	}
	if err := h.mailer.Send(r.Context(), codeMessage(email, code)); err != nil {
		return fmt.Errorf("send mail to %s: %w", email, err)
	}
	return nil
}

// verifyRequest — тело POST /auth/verify-code.
type verifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// verifyCode: код верен -> находим или создаём пользователя -> новая
// сессия. Код сгорает при проверке, поэтому войти по нему можно только
// один раз; повторный запрос с тем же кодом получает 400.
func (h *Handler) verifyCode(w http.ResponseWriter, r *http.Request) {
	var req verifyRequest
	if !httputil.Decode(w, r, &req) {
		return
	}
	email, err := user.NormalizeEmail(req.Email)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid_email")
		return
	}
	if !validCode(req.Code) {
		httputil.Error(w, http.StatusBadRequest, "invalid_code")
		return
	}

	ok, err := h.codes.ConsumeCode(r.Context(), email, req.Code)
	if err != nil {
		h.fail(w, r, fmt.Errorf("consume code %s: %w", email, err))
		return
	}
	if !ok {
		// Ответ одинаков для неверного кода, исчерпанных попыток и отсутствия
		// кода: иначе по поведению можно подобрать код, не отправляя письма.
		httputil.Error(w, http.StatusBadRequest, "invalid_code")
		return
	}

	u, err := h.users.FindOrCreateByEmail(r.Context(), email)
	if err != nil {
		h.fail(w, r, fmt.Errorf("find or create user %s: %w", email, err))
		return
	}
	if u.IsBlocked {
		httputil.Error(w, http.StatusForbidden, "user_blocked")
		return
	}
	if err := h.sessions.Issue(r.Context(), w, u); err != nil {
		h.fail(w, r, fmt.Errorf("issue session for %s: %w", u.ID, err))
	}
}

// fail пишет в лог причину сбоя и отвечает 500: на нашей стороне, клиенту
// она не нужна.
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
	httputil.Error(w, http.StatusInternalServerError, "internal")
}
