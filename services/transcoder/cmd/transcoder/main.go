package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	"github.com/mxbillx/audio-approve/pkg/storage"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_cutter"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_security"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/core/config"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/core/workers"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/ffmpeg_worker"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/lufs_checker"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/waveform_generator"
)

// shutdownTimeout — потолок на завершение HTTP при SIGTERM. Кроме healthz
// запросов нет: всю работу держат воркеры, их дожидается pool.Stop —
// drain (30s), отмена/Nak (10s) и NATS drain (5s) укладываются
// в stop_grace_period: 75s в docker-compose.yml.
const shutdownTimeout = 5 * time.Second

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

	s3Client, err := storage.New(ctx, cfg.S3)
	if err != nil {
		return err
	}

	pub, err := audio.Connect(cfg.NATS.URL, cfg.NATS.Token)
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}
	defer pub.Close()

	// Громкость, волна и нарезка считаются одним прогоном ffmpeg на трек:
	// исходник декодируется один раз, а не по разу на каждое измерение.
	cutter, err := audio_cutter.NewCutter()
	if err != nil {
		return fmt.Errorf("init audio cutter: %w", err)
	}
	ffmpeg := ffmpeg_worker.New(lufs_checker.NewChecker(), waveform_generator.NewGenerator(), cutter)

	// Пул читает задачи rooms из NATS (нарезка исходника, удаление файлов):
	// загрузки в сервис больше не приходят, исходник воркер берёт из S3.
	// При остановке пул дожидается уже взятых задач.
	pool, err := workers.New(cfg.Workers, pub, audio_security.NewValidator(), ffmpeg, s3Client)
	if err != nil {
		return fmt.Errorf("create worker pool: %w", err)
	}
	defer pool.Stop()

	// HTTP здесь только для healthz: публичных эндпоинтов у transcoder нет.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           mux,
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

	// Порядок остановки важен: сначала HTTP, затем pool.Stop() —
	// дорабатывающие воркеры публикуют события, и только потом pub.Close()
	// (Drain) — иначе audio.Ready уйдёт в закрытый NATS. Выполняется в
	// порядке defer (LIFO): srv.Shutdown -> pool.Stop -> pub.Close.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
