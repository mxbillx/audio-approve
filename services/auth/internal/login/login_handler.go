package login

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/mxbillx/audio-approve/pkg/mail"
	"github.com/mxbillx/audio-approve/pkg/ratelimit"
	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/services/auth/internal/core/httputil"
	"github.com/mxbillx/audio-approve/services/auth/internal/session"
	"github.com/mxbillx/audio-approve/services/auth/internal/user"
)

// Лимиты публичных ручек входа — защита от спама и перебора. Счётчики в Redis
// ведёт pkg/ratelimit, ключи: rl:<ручка>:<кого>. Смысл для пользователя: пара
// писем подряд, а при промахе — подожди до четверти часа, не сутки.
const (
	// sendCodeIPKeyPrefix — rl:send-code:ip:<ip>: писем за окно с одного
	// адреса. Один источник не может разослать коды по многим ящикам.
	sendCodeIPKeyPrefix = "rl:send-code:ip:"
	sendCodeIPLimit     = 5
	sendCodeIPWindow    = 15 * time.Minute

	// sendCodeEmailKeyPrefix — rl:send-code:email:<email>: писем за окно на
	// адрес. Блок не длиннее самого окна — максимум 15 минут.
	sendCodeEmailKeyPrefix = "rl:send-code:email:"
	sendCodeEmailLimit     = 5
	sendCodeEmailWindow    = 15 * time.Minute

	// sendCodeGlobalKey — rl:send-code:global: писем в сутки на весь сервис.
	// Потолок, который не пробить даже с многих адресов: рассылка спамера
	// не сожжёт квоту почтового провайдера, и вход остаётся доступен честным.
	sendCodeGlobalKey    = "rl:send-code:global"
	sendCodeGlobalLimit  = 100
	sendCodeGlobalWindow = 24 * time.Hour

	// verifyCodeIPKeyPrefix — rl:verify-code:ip:<ip>: проверок кода в минуту
	// с адреса. Сам код защищён пятью попытками и одноразовостью — лимит
	// останавливает заливку ручки запросами.
	verifyCodeIPKeyPrefix = "rl:verify-code:ip:"
	verifyCodeIPLimit     = 30
	verifyCodeWindow      = time.Minute
)

// Handler — эндпоинты фичи: POST /api/auth/send-code и POST /api/auth/verify-code.
// Оба публичные: пользователь ещё не вошёл.
type Handler struct {
	codes    *Repository
	users    *user.Repository
	sessions *session.Service
	mailer   mail.Sender
	limits   *ratelimit.Limiter
}

func NewHandler(codes *Repository, users *user.Repository, sessions *session.Service, mailer mail.Sender, limits *ratelimit.Limiter) *Handler {
	return &Handler{codes: codes, users: users, sessions: sessions, mailer: mailer, limits: limits}
}

// Register добавляет маршруты фичи в группу API.
func (h *Handler) Register(api *router.Group) {
	api.Public("POST", "/auth/send-code", h.sendCode)
	api.Public("POST", "/auth/verify-code", h.verifyCode)
}

// sendCodeRequest, sendCodeResponse — запрос и ответ POST /api/auth/send-code.
type (
	sendCodeRequest struct {
		Email string `json:"email"`
	}
	sendCodeResponse struct {
		ExpiresIn   int `json:"expires_in"`   // сколько секунд действует код
		ResendAfter int `json:"resend_after"` // через сколько секунд можно запросить новый
	}
)

// sendCode: проверка email -> пауза -> лимиты -> кулдаун -> код в Redis ->
// письмо. Ответ 200 одинаков для существующего и нового адреса: иначе по
// ответу можно узнать, у каких почт есть аккаунт. Пользователь создаётся
// позже, при верном коде.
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

	// Пауза между письмами проверяется ДО списания лимитов: повторный клик
	// по кнопке упирается в кулдаун и не сжигает окно «5 писем за 15 минут» —
	// кулдаун не отправка.
	left, err := h.codes.PeekCooldown(r.Context(), email)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if left > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int((left+time.Second-1)/time.Second)))
		httputil.Error(w, http.StatusTooManyRequests, "cooldown")
		return
	}

	// Лимиты — до кулдауна и генерации: заблокированный запрос не должен
	// ни тратить квоту почты, ни оставлять записи в Redis.
	retryAfter, err := h.allowSendCode(r.Context(), r, email)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if retryAfter > 0 {
		httputil.TooManyRequests(w, retryAfter)
		return
	}

	// Кулдаун берём до генерации и отправки: не чаще одного письма в минуту
	// на адрес, иначе можно выжечь лимиты почтового API. После peek возможна
	// гонка — параллельный запрос успел начать паузу; отвечаем тем же кодом.
	claimed, err := h.codes.StartCooldown(r.Context(), email)
	if err != nil {
		h.fail(w, r, fmt.Errorf("start cooldown %s: %w", email, err))
		return
	}
	if !claimed {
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

// allowSendCode списывает попытку отправки кода с адреса, ящика и сервиса —
// в этом порядке, чтобы заблокированный адрес не расходовал общие счётчики.
// retryAfter > 0 — лимит исчерпан, столько ждать до конца окна.
func (h *Handler) allowSendCode(ctx context.Context, r *http.Request, email string) (time.Duration, error) {
	ip := h.limits.ClientIP(r)
	for _, l := range []struct {
		key    string
		limit  int
		window time.Duration
	}{
		{sendCodeIPKeyPrefix + ip, sendCodeIPLimit, sendCodeIPWindow},
		{sendCodeEmailKeyPrefix + email, sendCodeEmailLimit, sendCodeEmailWindow},
		{sendCodeGlobalKey, sendCodeGlobalLimit, sendCodeGlobalWindow},
	} {
		allowed, retryAfter, err := h.limits.Allow(ctx, l.key, l.limit, l.window)
		if err != nil || !allowed {
			return retryAfter, err
		}
	}
	return 0, nil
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

// verifyRequest — тело POST /api/auth/verify-code.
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
	allowed, retryAfter, err := h.limits.Allow(r.Context(),
		verifyCodeIPKeyPrefix+h.limits.ClientIP(r), verifyCodeIPLimit, verifyCodeWindow)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if !allowed {
		httputil.TooManyRequests(w, retryAfter)
		return
	}

	res, err := h.codes.ConsumeCode(r.Context(), email, req.Code)
	if err != nil {
		h.fail(w, r, fmt.Errorf("consume code %s: %w", email, err))
		return
	}
	switch res {
	case ConsumeOK:
		// Код верен и сожжён: войти по нему можно только один раз.
	case ConsumeExhausted:
		// Попытки кончились, код аннулирован. Отдельный код ошибки: пользователю
		// нужен новый код, а не пятая правка цифры.
		httputil.Error(w, http.StatusBadRequest, "code_exhausted")
		return
	default:
		// Ответ одинаков для неверного кода и отсутствия кода: иначе по
		// поведению можно подобрать код, не отправляя письма.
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
