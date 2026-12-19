package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/mxbillx/audio-approve/pkg/middleware"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	pkgredis "github.com/mxbillx/audio-approve/pkg/redis"
	"github.com/mxbillx/audio-approve/pkg/storage"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_cutter"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_security"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/core/config"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/core/workers"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/lufs_checker"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/upload"
)

// shutdownTimeout — потолок на завершение активных HTTP-загрузок при SIGTERM.
// Вместе с drainTimeout (30s), abortTimeout (10s) и NATS drain (5s) укладывается
// в stop_grace_period: 75s в docker-compose.yml.
const shutdownTimeout = 15 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	validator := audio_security.NewValidator()

	s3Client, err := storage.New(ctx, cfg.S3)
	if err != nil {
		return err
	}

	rdb, err := pkgredis.New(ctx, cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer rdb.Close()

	tokenStore, err := upload.NewTokenStore(rdb)
	if err != nil {
		return fmt.Errorf("create token store: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	pub, err := audio.Connect(cfg.NATS.URL, cfg.NATS.Token)
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}
	defer pub.Close()

	// Пул переживает HTTP-запросы: при остановке дожидается уже взятых задач.
	pool, err := workers.New(cfg.Workers, pub.JetStream(), audio.JobsSubject,
		pub, lufs_checker.NewChecker(), audio_cutter.NewCutter(), s3Client)
	if err != nil {
		return fmt.Errorf("create worker pool: %w", err)
	}
	defer pool.Stop()

	upload.NewHandler(cfg.UploadToken, tokenStore, validator, pool, s3Client).Register(mux)

	// Загрузка — только с access-токеном пользователя (Authorization: Bearer)
	// помимо одноразового X-Upload-Token. Проверка локальная, без обращения к
	// auth; всё, что не перечислено в Public, защищено.
	handler := middleware.NewAuth(cfg.JWTToken, middleware.Public("GET /healthz")).Wrap(mux)

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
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

	// Порядок остановки важен: сначала HTTP (новые задачи не приходят),
	// затем pool.Stop() — дорабатывающие воркеры публикуют события, и
	// только потом pub.Close() (Drain) — иначе audio.Ready уйдёт в закрытый
	// NATS. Выполняется в порядке defer (LIFO): srv.Shutdown -> pool.Stop
	// -> pub.Close.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	return nil
}
