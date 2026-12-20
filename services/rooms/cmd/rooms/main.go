// rooms — HTTP-сервис комнат: комнаты с версиями аудио, загрузка оригиналов
// в S3 по presigned URL, таймкод-комментарии, публичные ссылки с паролем и
// лимиты тарифа. Тяжёлую работу с файлами делает transcoder: rooms ставит ему
// задачи в NATS и читает обратно события о готовности версий.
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

	"github.com/mxbillx/audio-approve/pkg/middleware"
	"github.com/mxbillx/audio-approve/pkg/nats"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	natssub "github.com/mxbillx/audio-approve/pkg/nats/subscription"
	pkgpostgres "github.com/mxbillx/audio-approve/pkg/postgres"
	"github.com/mxbillx/audio-approve/pkg/ratelimit"
	pkgredis "github.com/mxbillx/audio-approve/pkg/redis"
	"github.com/mxbillx/audio-approve/pkg/router"
	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
	"github.com/mxbillx/audio-approve/services/rooms/internal/comment"
	roomsconfig "github.com/mxbillx/audio-approve/services/rooms/internal/core/config"
	"github.com/mxbillx/audio-approve/services/rooms/internal/room"
	"github.com/mxbillx/audio-approve/services/rooms/internal/share"
	"github.com/mxbillx/audio-approve/services/rooms/internal/subscription"
	"github.com/mxbillx/audio-approve/services/rooms/internal/tmp"
)

// shutdownTimeout — потолок на доработку входящих HTTP-запросов при SIGTERM
// (хеш пароля и подпись ссылки — десятки миллисекунд). Вместе с остановкой
// консьюмеров (до 10s на текущее сообщение) и NATS drain укладывается
// в stop_grace_period: 30s в docker-compose.yml.
const shutdownTimeout = 10 * time.Second

// setupTimeout — потолок на создание стримов NATS при старте.
const setupTimeout = 10 * time.Second

// Имена durable-консьюмеров: под ними NATS хранит позицию чтения между
// перезапусками сервиса.
const (
	audioEventsDurable        = "rooms-audio-events"
	subscriptionEventsDurable = "rooms-subscription-events"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := roomsconfig.Load()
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

	s3, err := pkgstorage.New(ctx, cfg.S3)
	if err != nil {
		return fmt.Errorf("connect s3: %w", err)
	}

	pub, err := nats.Connect(cfg.NATS.URL, cfg.NATS.Token, "")
	if err != nil {
		return fmt.Errorf("connect nats: %w", err)
	}
	defer pub.Close()

	d := newDeps(cfg, pool, rdb, s3, pub)
	consumers, err := d.subscribe(ctx)
	if err != nil {
		return err
	}
	defer func() {
		for _, c := range consumers {
			c.Stop()
		}
	}()

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           d.handler(),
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

	// Порядок остановки важен: сначала HTTP — новые запросы не приходят;
	// вернувшись, run выполняет defer в обратном порядке: консьюмеры
	// дорабатывают текущее сообщение, затем NATS drain, и только потом
	// закрываются Postgres и Redis.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// deps — репозитории и хендлеры, собранные из подключений: так их видят
// и run, и e2e-тест.
type deps struct {
	rooms           *room.Repository
	versions        *room.VersionRepository
	subs            *subscription.Repository
	comments        *comment.Repository
	access          *room.Access
	limiter         *ratelimit.Limiter
	s3              *pkgstorage.Client
	pub             *nats.Publisher
	jwtSecret       string
	transcodeSecret string
}

func newDeps(cfg roomsconfig.Config, pool *pgxpool.Pool, rdb *redis.Client, s3 *pkgstorage.Client, pub *nats.Publisher) *deps {
	return &deps{
		rooms:           room.NewRepository(pool),
		versions:        room.NewVersionRepository(pool),
		subs:            subscription.NewRepository(pool),
		comments:        comment.NewRepository(pool),
		access:          room.NewAccess(cfg.JWTToken),
		limiter:         ratelimit.New(rdb, cfg.TrustProxy),
		s3:              s3,
		pub:             pub,
		jwtSecret:       cfg.JWTToken,
		transcodeSecret: cfg.TranscodeToken,
	}
}

// handler собирает роутер сервиса: /healthz и группа API /api/v1, в которой
// фичи регистрируют свои маршруты.
func (d *deps) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Каждая фича работает со своим repository; там, где нужны данные другой
	// фичи, берёт её репозиторий напрямую. Доступ гостей к комнате для всех
	// публичных ручек решает один room.Access.
	//
	// Право доступа фича задаёт сама при регистрации: HandleFunc требует
	// валидный access-токен (по умолчанию), Public и Optional — нет, право
	// каждого гостя проверяет сам хендлер (room.Access). Проверка подписи
	// локальная, общим ключом JWT_TOKEN, без обращения к БД. Плеер ходит за
	// плейлистом и каждым сегментом в сервис.
	api := router.New(mux, "/api/v1", middleware.NewAuth(d.jwtSecret))
	room.NewHandler(d.rooms, d.versions, d.subs, d.pub).Register(api)
	room.NewVersionHandler(d.rooms, d.versions, d.subs, d.access, d.s3, d.transcodeSecret, d.pub).Register(api)
	comment.NewHandler(d.rooms, d.versions, d.access, d.comments, d.limiter).Register(api)
	share.NewHandler(d.rooms, d.versions, d.comments, d.access, d.limiter).Register(api)
	subscription.NewHandler(d.subs).Register(api)
	// Временные ручки для проверок — до прода удалить вместе с папкой tmp.
	tmp.NewHandler(d.pub).Register(api)
	return mux
}

// subscribe гарантирует стримы и запускает durable-консьюмеры событий: аудио
// (статусы версий) и подписки (заморозка и разморозка по тарифу).
func (d *deps) subscribe(ctx context.Context) ([]*nats.Consumer, error) {
	// Стримы rooms гарантирует себе сам, а не ждёт продюсеров: сервис должен
	// ставить задачи и читать события, даже если transcoder ещё не поднимался.
	setupCtx, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()
	for _, ensure := range []func(context.Context, *nats.Publisher) error{
		audio.EnsureEventsStream, audio.EnsureJobsStream, natssub.EnsureEventsStream,
	} {
		if err := ensure(setupCtx, d.pub); err != nil {
			return nil, fmt.Errorf("ensure nats streams: %w", err)
		}
	}

	audioEvents, err := nats.Subscribe(ctx, d.pub, audio.EventsStream, audio.EventsSubject, audioEventsDurable, d.onAudioEvent)
	if err != nil {
		return nil, err
	}
	subscriptionEvents, err := nats.Subscribe(ctx, d.pub, natssub.EventsStream, natssub.EventsSubject,
		subscriptionEventsDurable, d.subs.OnSubscriptionEvent)
	if err != nil {
		audioEvents.Stop()
		return nil, err
	}
	return []*nats.Consumer{audioEvents, subscriptionEvents}, nil
}

// onAudioEvent применяет событие transcoder-а к версии. Событие ready по
// версии, которую удалили во время нарезки, возвращает задачу на уборку её
// файлов — ставим её, иначе нарезка останется в S3 навсегда.
func (d *deps) onAudioEvent(ctx context.Context, data []byte) error {
	cleanup, err := d.versions.OnAudioEvent(ctx, data)
	if err != nil {
		return err
	}
	if cleanup == nil {
		return nil
	}
	if err := audio.PublishFileDelete(ctx, d.pub, *cleanup); err != nil {
		return fmt.Errorf("publish file delete job %s: %w", cleanup.JobID, err)
	}
	return nil
}
