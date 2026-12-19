package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mxbillx/audio-approve/pkg/mail"
	"github.com/mxbillx/audio-approve/pkg/middleware"
	pkgpostgres "github.com/mxbillx/audio-approve/pkg/postgres"
	"github.com/mxbillx/audio-approve/pkg/ratelimit"
	pkgredis "github.com/mxbillx/audio-approve/pkg/redis"
	"github.com/mxbillx/audio-approve/pkg/router"
	"github.com/mxbillx/audio-approve/services/auth/internal/admin"
	authconfig "github.com/mxbillx/audio-approve/services/auth/internal/core/config"
	"github.com/mxbillx/audio-approve/services/auth/internal/login"
	"github.com/mxbillx/audio-approve/services/auth/internal/session"
	"github.com/mxbillx/audio-approve/services/auth/internal/user"
)

// shutdownTimeout — потолок на доработку входящих HTTP-запросов при SIGTERM
// (send-code может ждать ответа почтового API). Вместе с закрытием Postgres
// и Redis укладывается в stop_grace_period: 15s в docker-compose.yml.
const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := authconfig.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pkgpostgres.New(ctx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer pool.Close()

	rdb, err := pkgredis.New(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer rdb.Close()

	mailer, err := mail.New(cfg.Mail)
	if err != nil {
		return err
	}

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           newHandler(cfg, pool, rdb, mailer),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("listening on %s", cfg.Addr())
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	log.Println("shutting down...")

	// srv.Shutdown дожидается входящих запросов; Postgres и Redis закрываются
	// после — в defer, когда активных запросов уже нет.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// newHandler собирает роутер сервиса: /healthz и группа API /api/v1, в которой
// фичи регистрируют свои маршруты.
func newHandler(cfg authconfig.Config, pool *pgxpool.Pool, rdb *redis.Client, mailer mail.Sender) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Каждая фича работает со своим repository; там, где нужны данные другой
	// фичи, берёт её репозиторий или сервис напрямую.
	users := user.NewRepository(pool)
	sessions := session.NewService(session.NewRepository(rdb), cfg.JWTToken)

	// Все маршруты сервиса, кроме /healthz, лежат в группе /api/v1. Право
	// доступа фича задаёт сама при регистрации: HandleFunc требует валидный
	// access-токен (по умолчанию), Public и Optional — нет. Проверка подписи
	// локальная, общим ключом JWT_TOKEN, без обращения к БД.
	api := router.New(mux, "/api/v1", middleware.NewAuth(cfg.JWTToken))

	user.NewHandler(users).Register(api)
	// Хеш одноразовых кодов — HMAC тем же общим ключом JWT_TOKEN: по дампу
	// Redis действующий код не узнать.
	login.NewHandler(login.NewRepository(rdb, cfg.JWTToken), users, sessions, mailer, ratelimit.New(rdb, cfg.TrustProxy)).Register(api)
	session.NewHandler(sessions, users).Register(api)
	admin.NewHandler(admin.NewRepository(pool)).Register(api)
	return mux
}
