package main

// Интеграционный тест всего сервиса поверх настоящих Postgres, Redis и NATS
// (S3 — подделка с настоящим minio-клиентом): маршруты, мидлварь, SQL,
// транзакции лимитов, консьюмеры событий и presigned URL работают вместе.
//
// Запускается только с TEST_POSTGRES_DSN, TEST_REDIS_ADDR и TEST_NATS_URL —
// против одноразовых контейнеров. Свою БД тест создаёт и удаляет сам, база из
// DSN остаётся как была; в Redis остаются только ключи с TTL.
//
//	docker run -d --rm -p 127.0.0.1:55432:5432 -e POSTGRES_PASSWORD=postgres postgres:18-alpine
//	docker run -d --rm -p 127.0.0.1:56379:6379 redis:7-alpine
//	docker run -d --rm -p 127.0.0.1:54222:4222 nats:2.11-alpine -js
//	TEST_POSTGRES_DSN='postgres://postgres:postgres@127.0.0.1:55432/postgres?sslmode=disable' \
//	TEST_REDIS_ADDR=127.0.0.1:56379 TEST_NATS_URL=nats://127.0.0.1:54222 \
//	go test ./services/rooms/cmd/rooms

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/redis/go-redis/v9"

	"github.com/mxbillx/audio-approve/pkg/config"
	"github.com/mxbillx/audio-approve/pkg/nats"
	"github.com/mxbillx/audio-approve/pkg/nats/audio"
	natssub "github.com/mxbillx/audio-approve/pkg/nats/subscription"
	pkgstorage "github.com/mxbillx/audio-approve/pkg/storage"
	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
	transcodetoken "github.com/mxbillx/audio-approve/pkg/token/transcode_token"
	roomsconfig "github.com/mxbillx/audio-approve/services/rooms/internal/core/config"
)

const (
	testJWTSecret       = "e2e-test-jwt-secret"
	testTranscodeSecret = "e2e-test-transcode-secret"
	bucket              = "bucket-audioapprove"

	// freeMaxFile — предел одного файла на Free (50 МБ): два таких занимают
	// всё место тарифа.
	freeMaxFile = 50 << 20

	// Лимиты публичных ручек — те же, что в internal/comment и internal/share.
	commentsPerMinute = 10
	unlockAttempts    = 5

	// commentKey — счётчик лимита комментариев для адреса теста.
	commentKey = "rl:comment:127.0.0.1"
)

var (
	ownerID    = "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2c"
	strangerID = "0196f3a2-7c1b-7cc1-9a6e-0f2f5f6a1b2d"
)

// Ответы API, как их видит фронт.
type (
	roomJSON struct {
		ID           string        `json:"id"`
		Title        string        `json:"title"`
		ShareSlug    string        `json:"share_slug"`
		PlanTier     string        `json:"plan_tier"`
		AccessMode   string        `json:"access_mode"`
		AccessStatus string        `json:"access_status"`
		Theme        string        `json:"theme"`
		Versions     []versionJSON `json:"versions"`
		Comments     []commentJSON `json:"comments"`
	}
	versionJSON struct {
		ID               string   `json:"id"`
		SlotLabel        string   `json:"slot_label"`
		Position         int      `json:"position"`
		DisplayName      string   `json:"display_name"`
		DurationMS       *int     `json:"duration_ms"`
		Lufs             *float64 `json:"lufs"`
		FileSizeBytes    int64    `json:"file_size_bytes"`
		ProcessingStatus string   `json:"processing_status"`
		AccessStatus     string   `json:"access_status"`
		AllowDownload    bool     `json:"allow_download"`
	}
	commentJSON struct {
		ID          string  `json:"id"`
		AuthorID    *string `json:"author_id"`
		GuestName   *string `json:"guest_name"`
		TimestampMS int     `json:"timestamp_ms"`
		Body        string  `json:"body"`
		IsResolved  bool    `json:"is_resolved"`
	}
	uploadJSON struct {
		AudioID        string `json:"audio_id"`
		UploadURL      string `json:"upload_url"`
		TranscodeToken string `json:"transcode_token"`
		ExpiresIn      int    `json:"expires_in"`
	}
	meJSON struct {
		PlanTier         string `json:"plan_tier"`
		MaxRooms         int    `json:"max_rooms"`
		RoomsUsed        int    `json:"rooms_used"`
		MaxVersions      int    `json:"max_versions"`
		MaxStorageBytes  int64  `json:"max_storage_bytes"`
		StorageUsedBytes int64  `json:"storage_used_bytes"`
		MaxFileSizeBytes int64  `json:"max_file_size_bytes"`
		UploadsUsed      int    `json:"uploads_used"`
		MaxUploads       *int   `json:"max_uploads"`
	}
	linkJSON struct {
		URL       string `json:"url"`
		ExpiresIn int    `json:"expires_in"`
	}
)

// manifest — плейлист, который «положил» transcoder: адреса файлов в нём
// относительные, как их пишет ffmpeg.
const manifest = "#EXTM3U\n#EXT-X-VERSION:7\n#EXT-X-MAP:URI=\"init.mp4\"\n#EXTINF:6.016000,\nseg_000.m4s\n" +
	"#EXTINF:4.008000,\nseg_001.m4s\n#EXT-X-ENDLIST\n"

// fakeS3 — кусок S3, нужный rooms: PUT по presigned URL, HEAD оригинала и GET
// плейлиста. Подпись не проверяет: проверяется, что ссылка ведёт в хранилище и
// кладёт файл под нужным ключом. Загруженные клиентом оригиналы хранит только
// по размеру; файлы нарезки тест кладёт сам (put) — с телом.
type fakeS3 struct {
	mu     sync.Mutex
	sizes  map[string]int64
	bodies map[string][]byte
}

// put кладёт файл нарезки, как это сделал бы transcoder.
func (f *fakeS3) put(key string, body []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.bodies[key] = body
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")

	f.mu.Lock()
	defer f.mu.Unlock()

	switch r.Method {
	case http.MethodPut:
		n, _ := io.Copy(io.Discard, r.Body)
		f.sizes[key] = n
		w.Header().Set("ETag", `"etag"`)
	case http.MethodHead:
		size, ok := f.size(key)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("ETag", `"etag"`)
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	case http.MethodGet:
		body, ok := f.bodies[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("ETag", `"etag"`)
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write(body)
	case http.MethodDelete:
		delete(f.sizes, key)
		delete(f.bodies, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// size — размер объекта: у файла нарезки — длина тела, у оригинала — сколько
// байт положил клиент.
func (f *fakeS3) size(key string) (int64, bool) {
	if body, ok := f.bodies[key]; ok {
		return int64(len(body)), true
	}
	n, ok := f.sizes[key]
	return n, ok
}

// newTestS3 поднимает fakeS3 и minio-клиент на него: тот же адрес — и сервису
// (HEAD оригинала, GET плейлиста), и «браузеру» (PUT по presigned URL).
func newTestS3(t *testing.T) (*fakeS3, *pkgstorage.Client, *httptest.Server) {
	t.Helper()
	s3 := &fakeS3{sizes: map[string]int64{}, bodies: map[string][]byte{}}
	srv := httptest.NewTLSServer(s3)
	t.Cleanup(srv.Close)

	mc, err := minio.New(srv.Listener.Addr().String(), &minio.Options{
		Creds:        credentials.NewStaticV4("key", "secret", ""),
		Region:       "ru-central-1",
		Secure:       true,
		BucketLookup: minio.BucketLookupPath,
		Transport:    srv.Client().Transport,
	})
	if err != nil {
		t.Fatalf("minio.New: %v", err)
	}
	return s3, &pkgstorage.Client{MC: mc, Bucket: bucket, Presign: mc}, srv
}

// zeroReader бесконечно отдаёт нули: «аудиофайл» любого размера без памяти.
type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

// upload кладёт файл из size байт по presigned URL — как это сделал бы браузер.
func upload(t *testing.T, srv *httptest.Server, uploadURL string, size int64) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, uploadURL, io.LimitReader(zeroReader{}, size))
	if err != nil {
		t.Fatalf("PUT presigned url: %v", err)
	}
	req.ContentLength = size
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("PUT presigned url: %v", err)
	}
	defer resp.Body.Close()
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		t.Fatalf("PUT presigned url: read response: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT presigned url: status = %d, want 200", resp.StatusCode)
	}
}

// client ходит в сервис как фронт: с access-токеном пользователя или гостевым
// токеном комнаты в Authorization: Bearer, либо анонимно.
type client struct {
	t     *testing.T
	base  string
	token string
}

// as возвращает того же клиента для подтеста: проверки должны ронять подтест,
// а не весь тест.
func (c *client) as(t *testing.T) *client {
	return &client{t: t, base: c.base, token: c.token}
}

func (c *client) call(method, path, body string, header http.Header) (int, string, http.Header) {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, strings.TrimSpace(string(raw)), resp.Header
}

// want — call с проверкой статуса; тело и заголовки — вызывающему.
func (c *client) want(method, path, body string, status int, header ...http.Header) (string, http.Header) {
	c.t.Helper()
	var h http.Header
	if len(header) > 0 {
		h = header[0]
	}
	got, raw, respHeader := c.call(method, path, body, h)
	if got != status {
		c.t.Fatalf("%s %s: status = %d, want %d (body %q)", method, path, got, status, raw)
	}
	return raw, respHeader
}

// noRedirect — клиент без следования редиректам: так проверяется Location.
var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

// redirect — GET без следования редиректу: возвращает статус и Location.
func (c *client) redirect(p string) (int, string) {
	c.t.Helper()
	req, err := http.NewRequest(http.MethodGet, c.base+p, nil)
	if err != nil {
		c.t.Fatalf("GET %s: %v", p, err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		c.t.Fatalf("GET %s: %v", p, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, resp.Header.Get("Location")
}

// fetch — GET по абсолютной ссылке (например, подписанной): статус и тело.
func fetch(t *testing.T, srv *httptest.Server, url string) (int, string) {
	t.Helper()
	resp, err := srv.Client().Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("GET %s: read body: %v", url, err)
	}
	return resp.StatusCode, string(body)
}

func body(v any) string {
	raw, _ := json.Marshal(v)
	return string(raw)
}

func decode[T any](t *testing.T, raw string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("decode %q: %v", raw, err)
	}
	return v
}

// getJSON отвечает телом T на GET, который должен пройти со статусом 200.
func getJSON[T any](t *testing.T, c *client, path string) T {
	t.Helper()
	raw, _ := c.want(http.MethodGet, path, "", http.StatusOK)
	return decode[T](t, raw)
}

func accessToken(t *testing.T, userID string) string {
	t.Helper()
	token, err := accesstoken.Generate(testJWTSecret, userID, accesstoken.RoleUser)
	if err != nil {
		t.Fatalf("access token: %v", err)
	}
	return token
}

// adminToken выпускает access-токен роли admin — под ним ходят админские ручки.
func adminToken(t *testing.T) string {
	t.Helper()
	token, err := accesstoken.Generate(testJWTSecret, uuid.NewString(), accesstoken.RoleAdmin)
	if err != nil {
		t.Fatalf("admin token: %v", err)
	}
	return token
}

// str печатает необязательную строку из ответа (nil — как <nil>).
func str(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}

// path собирает путь к ручке комнаты.
func path(roomID, suffix string) string {
	return "/api/rooms/" + roomID + suffix
}

// version достаёт версию из карточки комнаты владельца.
func version(t *testing.T, c *client, roomID, versionID string) versionJSON {
	t.Helper()
	for _, v := range getJSON[roomJSON](t, c, path(roomID, "")).Versions {
		if v.ID == versionID {
			return v
		}
	}
	t.Fatalf("version %s not found in room %s", versionID, roomID)
	return versionJSON{}
}

// issueUpload получает ссылку на загрузку файла fileName размером size.
func issueUpload(t *testing.T, c *client, roomID, fileName string, size int64) uploadJSON {
	t.Helper()
	raw, _ := c.want(http.MethodPost, path(roomID, "/versions/upload-url"),
		body(map[string]any{"file_name": fileName, "file_size_bytes": size}), http.StatusOK)
	return decode[uploadJSON](t, raw)
}

// confirmed — заголовок подтверждения загрузки с токеном ссылки up.
func confirmed(up uploadJSON) http.Header {
	hdr := http.Header{}
	hdr.Set("X-Transcode-Token", up.TranscodeToken)
	return hdr
}

// uploadAndConfirm проходит путь клиента целиком: ссылка -> файл в S3 ->
// подтверждение токеном; возвращает созданную версию.
func uploadAndConfirm(t *testing.T, c *client, s3Srv *httptest.Server, roomID, fileName string, size int64) versionJSON {
	t.Helper()
	up := issueUpload(t, c, roomID, fileName, size)
	upload(t, s3Srv, up.UploadURL, size)
	raw, _ := c.want(http.MethodPost, path(roomID, "/versions"), "", http.StatusCreated, confirmed(up))
	return decode[versionJSON](t, raw)
}

// mintToken выпускает transcode-токен, которого rooms не выдавал: так
// проверяются отказы подтверждения, не зависящие от ссылки на загрузку.
func mintToken(t *testing.T, userID, roomID string) string {
	t.Helper()
	audioID := uuid.NewString()
	token, err := transcodetoken.Generate(testTranscodeSecret, transcodetoken.Claims{
		UserID:         userID,
		RoomID:         roomID,
		AudioID:        audioID,
		S3OriginalKey:  audio.OriginalKey(audioID, ".wav"),
		DisplayName:    "x",
		MaxUploadBytes: freeMaxFile,
		MaxDurationSec: 300,
	})
	if err != nil {
		t.Fatalf("transcode token: %v", err)
	}
	return token
}

// waitUntil опрашивает cond, пока она не выполнится (консьюмеры событий
// работают асинхронно).
func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// streamState возвращает стрим NATS и его состояние.
func streamState(t *testing.T, js jetstream.JetStream, stream string) (jetstream.Stream, jetstream.StreamState) {
	t.Helper()
	strm, err := js.Stream(context.Background(), stream)
	if err != nil {
		t.Fatalf("stream %s: %v", stream, err)
	}
	info, err := strm.Info(context.Background())
	if err != nil {
		t.Fatalf("stream %s: info: %v", stream, err)
	}
	return strm, info.State
}

// lastSeq — номер последнего сообщения стрима.
func lastSeq(t *testing.T, js jetstream.JetStream, stream string) uint64 {
	t.Helper()
	_, state := streamState(t, js, stream)
	return state.LastSeq
}

// lastJob возвращает subject и payload последней задачи в AUDIO_JOBS.
func lastJob(t *testing.T, js jetstream.JetStream) (string, []byte) {
	t.Helper()
	strm, state := streamState(t, js, audio.JobsStream)
	if state.Msgs == 0 {
		t.Fatalf("stream %s: no jobs published", audio.JobsStream)
	}
	msg, err := strm.GetMsg(context.Background(), state.LastSeq)
	if err != nil {
		t.Fatalf("get job %d: %v", state.LastSeq, err)
	}
	return msg.Subject, msg.Data
}

// waitConsumed ждёт, пока durable-консьюмер подтвердит сообщение seq: так
// проверяют события, видимого следствия у которых нет, — их должны проигнорировать.
func waitConsumed(t *testing.T, js jetstream.JetStream, stream, durable string, seq uint64) {
	t.Helper()
	cons, err := js.Consumer(context.Background(), stream, durable)
	if err != nil {
		t.Fatalf("consumer %s: %v", durable, err)
	}
	deadline := time.Now().Add(5 * time.Second)
	var floor uint64
	for {
		if info, err := cons.Info(context.Background()); err == nil {
			floor = info.AckFloor.Stream
			if floor >= seq {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s to ack message %d (ack floor %d)", durable, seq, floor)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestEndToEnd(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	redisAddr := os.Getenv("TEST_REDIS_ADDR")
	natsURL := os.Getenv("TEST_NATS_URL")
	if dsn == "" || redisAddr == "" || natsURL == "" {
		t.Skip("TEST_POSTGRES_DSN, TEST_REDIS_ADDR and TEST_NATS_URL are required")
	}
	ctx := context.Background()

	pool := newTestDatabase(t, ctx, dsn)
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(ctx).Err(); err != nil {
		t.Fatalf("ping redis: %v", err)
	}
	// Счётчик живёт минуту: повторный запуск теста не должен получить 429
	// за комментарии прошлой попытки.
	rdb.Del(ctx, commentKey)
	s3, s3Client, s3Srv := newTestS3(t)

	pub, err := nats.Connect(natsURL, "", "")
	if err != nil {
		t.Fatalf("connect nats: %v", err)
	}
	// Продюсеры событий: transcoder здесь нет, события аудио и подписки шлём как они.
	events, err := audio.Connect(natsURL, "")
	if err != nil {
		t.Fatalf("connect nats (audio): %v", err)
	}
	subs, err := natssub.Connect(natsURL, "")
	if err != nil {
		t.Fatalf("connect nats (subscription): %v", err)
	}
	js := pub.JetStream()

	d := newDeps(roomsconfig.Config{Common: config.Common{
		JWTToken:       testJWTSecret,
		TranscodeToken: testTranscodeSecret,
	}}, pool, rdb, s3Client, pub)
	consumers, err := d.subscribe(ctx)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	srv := httptest.NewServer(d.handler())
	t.Cleanup(func() {
		// Как в run: HTTP -> консьюмеры -> NATS -> Redis.
		srv.Close()
		for _, c := range consumers {
			c.Stop()
		}
		pub.Close()
		events.Close()
		subs.Close()
		rdb.Close()
	})

	owner := &client{t: t, base: srv.URL, token: accessToken(t, ownerID)}
	stranger := &client{t: t, base: srv.URL, token: accessToken(t, strangerID)}
	guest := &client{t: t, base: srv.URL}

	var (
		roomID, slug string
		verA, verB   versionJSON
	)

	t.Run("новый пользователь — на Free", func(t *testing.T) {
		o := owner.as(t)
		raw, _ := o.want(http.MethodGet, "/api/subscriptions/me", "", http.StatusOK)
		// Пока subscription service не прислал событие, действуют лимиты Free.
		if raw != `{"plan_tier":"free","max_rooms":1,"rooms_used":0,"max_versions":2,"max_storage_bytes":104857600,`+
			`"storage_used_bytes":0,"max_file_size_bytes":52428800,"max_audio_duration_ms":300000,"uploads_used":0,"max_uploads":6}` {
			t.Errorf("me = %s", raw)
		}
	})

	t.Run("комната создаётся, на Free — только одна", func(t *testing.T) {
		o := owner.as(t)
		for _, tc := range []struct{ name, req, code string }{
			{"пустое название", `{"title":"   "}`, "invalid_title"},
			{"неизвестный режим доступа", `{"title":"My mix","access_mode":"friends"}`, "invalid_access_mode"},
			{"неизвестное оформление", `{"title":"My mix","theme":"neon"}`, "invalid_theme"},
			{"пароль у публичной", `{"title":"My mix","password":"1234"}`, "password_not_required"},
			{"password-комната без пароля", `{"title":"My mix","access_mode":"password"}`, "invalid_password"},
			{"опечатка в поле", `{"titel":"My mix"}`, "invalid_json"},
		} {
			raw, _ := o.want(http.MethodPost, "/api/rooms", tc.req, http.StatusBadRequest)
			if raw != `{"error":"`+tc.code+`"}` {
				t.Errorf("%s: body = %s, want %s", tc.name, raw, tc.code)
			}
		}

		raw, _ := o.want(http.MethodPost, "/api/rooms", `{"title":"  My mix "}`, http.StatusCreated)
		rm := decode[roomJSON](t, raw)
		if rm.Title != "My mix" || rm.AccessMode != "public" || rm.AccessStatus != "active" || rm.PlanTier != "free" ||
			rm.Theme != "light" || rm.ID == "" || len(rm.ShareSlug) != 22 {
			t.Fatalf("room = %s, want trimmed title, public active Free room in the default theme with id and slug", raw)
		}
		roomID, slug = rm.ID, rm.ShareSlug

		raw, _ = o.want(http.MethodPost, "/api/rooms", `{"title":"Second"}`, http.StatusForbidden)
		if raw != `{"error":"room_limit_reached"}` {
			t.Errorf("second room: body = %s, want room_limit_reached", raw)
		}
	})

	t.Run("чужое и анонимное закрыто", func(t *testing.T) {
		o, s, g := owner.as(t), stranger.as(t), guest.as(t)
		p := path(roomID, "")
		for _, tc := range []struct{ method, p string }{
			{http.MethodGet, p}, {http.MethodPatch, p}, {http.MethodDelete, p},
			{http.MethodPost, p + "/versions/upload-url"},
			{http.MethodDelete, p + "/versions/" + uuid.NewString()},
			{http.MethodPatch, p + "/comments/" + uuid.NewString() + "/resolve"},
		} {
			raw, _ := s.want(tc.method, tc.p, "", http.StatusNotFound)
			if raw != `{"error":"room_not_found"}` {
				t.Errorf("stranger %s %s: body = %s, want room_not_found", tc.method, tc.p, raw)
			}
		}

		for _, tc := range []struct{ method, p string }{
			{http.MethodGet, "/api/rooms"}, {http.MethodPost, "/api/rooms"},
			{http.MethodGet, "/api/subscriptions/me"},
			{http.MethodGet, p + "/versions/upload-url"}, {http.MethodPost, p + "/versions"},
			{http.MethodGet, "/api/unknown"},
		} {
			raw, _ := g.want(tc.method, tc.p, "", http.StatusUnauthorized)
			if raw != `{"error":"unauthorized"}` {
				t.Errorf("anonymous %s %s: body = %s, want unauthorized", tc.method, tc.p, raw)
			}
		}
		g.want(http.MethodGet, "/healthz", "", http.StatusOK)

		raw, _ := o.want(http.MethodGet, "/api/rooms/not-a-uuid", "", http.StatusBadRequest)
		if raw != `{"error":"invalid_room_id"}` {
			t.Errorf("GET room with bad id: body = %s, want invalid_room_id", raw)
		}
		if rooms := getJSON[[]roomJSON](t, o, "/api/rooms"); len(rooms) != 1 || rooms[0].ID != roomID || rooms[0].Theme != "light" {
			t.Errorf("list = %+v, want the one room in the default theme", rooms)
		}

		o.want(http.MethodPatch, p, `{}`, http.StatusBadRequest)
		o.want(http.MethodPatch, p, `{"title":" "}`, http.StatusBadRequest)
		raw, _ = o.want(http.MethodPatch, p, `{"title":"  Studio  "}`, http.StatusOK)
		if rm := decode[roomJSON](t, raw); rm.Title != "Studio" || rm.AccessMode != "public" || rm.Theme != "light" {
			t.Errorf("patched room = %s, want renamed Studio", raw)
		}
		// Оформление меняется только на известное; пустое — как не переданное.
		raw, _ = o.want(http.MethodPatch, p, `{"theme":"noir"}`, http.StatusOK)
		if rm := decode[roomJSON](t, raw); rm.Theme != "noir" || rm.Title != "Studio" {
			t.Errorf("patch theme: body = %s, want noir with the title kept", raw)
		}
		for _, tc := range []struct{ req, code string }{
			{`{"theme":"neon"}`, "invalid_theme"},
			{`{"theme":""}`, "empty_patch"},
		} {
			raw, _ = o.want(http.MethodPatch, p, tc.req, http.StatusBadRequest)
			if raw != `{"error":"`+tc.code+`"}` {
				t.Errorf("patch %s: body = %s, want %s", tc.req, raw, tc.code)
			}
		}
		if rm := getJSON[roomJSON](t, o, p); rm.Title != "Studio" || rm.Theme != "noir" || rm.Versions == nil {
			t.Errorf("room detail: title %q, theme %q, versions nil = %v; want Studio, noir and []", rm.Title, rm.Theme, rm.Versions == nil)
		}
	})

	t.Run("upload-url проверяет заявку до выдачи ссылки", func(t *testing.T) {
		o := owner.as(t)
		p := path(roomID, "/versions/upload-url")
		for _, tc := range []struct {
			name, req string
			status    int
			code      string
		}{
			{"файл без расширения", `{"file_name":"mix","file_size_bytes":2048}`, http.StatusBadRequest, "invalid_file"},
			{"нулевой размер", `{"file_name":"mix.wav","file_size_bytes":0}`, http.StatusBadRequest, "invalid_file"},
			{"больше предела файла тарифа", fmt.Sprintf(`{"file_name":"mix.wav","file_size_bytes":%d}`, freeMaxFile+1), http.StatusRequestEntityTooLarge, "file_too_large"},
			{"пустое имя версии", `{"file_name":"mix.wav","file_size_bytes":2048,"display_name":"  "}`, http.StatusBadRequest, "invalid_display_name"},
		} {
			raw, _ := o.want(http.MethodPost, p, tc.req, tc.status)
			if raw != `{"error":"`+tc.code+`"}` {
				t.Errorf("%s: body = %s, want %s", tc.name, raw, tc.code)
			}
		}

		raw, _ := o.want(http.MethodPost, p, `{"file_name":"My Song.FLAC","file_size_bytes":2048}`, http.StatusOK)
		up := decode[uploadJSON](t, raw)
		u, err := url.Parse(up.UploadURL)
		switch {
		case err != nil:
			t.Fatalf("upload_url = %q: %v", up.UploadURL, err)
		case u.Path != "/"+bucket+"/audio-original/"+up.AudioID+".flac":
			t.Errorf("upload_url path = %q, want presigned PUT of audio-original/<audio_id>.flac", u.Path)
		case up.ExpiresIn != 900 || up.TranscodeToken == "":
			t.Errorf("response = %s, want 15-minute link and token", raw)
		}
	})

	t.Run("подтверждение без токена, с чужим токеном и без файла отвергается", func(t *testing.T) {
		o := owner.as(t)
		p := path(roomID, "/versions")
		for _, tc := range []struct {
			name, token string
			status      int
			code        string
		}{
			{"без токена", "", http.StatusBadRequest, "transcode_token_required"},
			{"мусор в токене", "garbage", http.StatusUnauthorized, "invalid_transcode_token"},
			{"токен другого пользователя", mintToken(t, strangerID, roomID), http.StatusForbidden, "forbidden"},
			{"токен другой комнаты", mintToken(t, ownerID, uuid.NewString()), http.StatusForbidden, "forbidden"},
			{"файл не загружен", mintToken(t, ownerID, roomID), http.StatusBadRequest, "file_not_uploaded"},
		} {
			var hdr http.Header
			if tc.token != "" {
				hdr = http.Header{}
				hdr.Set("X-Transcode-Token", tc.token)
			}
			raw, _ := o.want(http.MethodPost, p, "", tc.status, hdr)
			if raw != `{"error":"`+tc.code+`"}` {
				t.Errorf("%s: body = %s, want %s", tc.name, raw, tc.code)
			}
		}
		raw, _ := o.want(http.MethodPost, "/api/rooms/not-a-uuid/versions", "", http.StatusBadRequest)
		if raw != `{"error":"invalid_room_id"}` {
			t.Errorf("bad room id: body = %s, want invalid_room_id", raw)
		}
	})

	t.Run("загрузка по ссылке и подтверждение создают версию и задачу", func(t *testing.T) {
		o := owner.as(t)
		up := issueUpload(t, o, roomID, "mix.WAV", freeMaxFile)
		upload(t, s3Srv, up.UploadURL, freeMaxFile)
		key := "audio-original/" + up.AudioID + ".wav"
		if size, ok := s3.size(key); !ok || size != freeMaxFile {
			t.Errorf("S3 object %s: size %d, present %v; want %d", key, size, ok, freeMaxFile)
		}

		raw, _ := o.want(http.MethodPost, path(roomID, "/versions"), "", http.StatusCreated, confirmed(up))
		verA = decode[versionJSON](t, raw)
		if verA.ID != up.AudioID || verA.SlotLabel != "A" || verA.Position != 1 || verA.DisplayName != "mix" ||
			verA.FileSizeBytes != freeMaxFile || verA.ProcessingStatus != "pending" || verA.AccessStatus != "active" ||
			verA.DurationMS != nil || verA.Lufs != nil {
			t.Errorf("version A = %s", raw)
		}

		subject, data := lastJob(t, js)
		var job audio.TranscodeJob
		if err := json.Unmarshal(data, &job); err != nil {
			t.Fatalf("job payload %s: %v", data, err)
		}
		if subject != audio.TranscodeJobsSubject || job.AudioID != verA.ID || job.RoomID != roomID || job.UserID != ownerID ||
			job.S3OriginalKey != key || job.S3StreamPrefix != "audio-stream/"+verA.ID ||
			job.MaxUploadBytes != freeMaxFile || job.MaxDurationSec != 300 || job.JobID == "" {
			t.Errorf("job = %s %s", subject, data)
		}

		// Повтор подтверждения (клиент ретраит после сбоя) возвращает ту же версию.
		raw, _ = o.want(http.MethodPost, path(roomID, "/versions"), "", http.StatusOK, confirmed(up))
		if got := decode[versionJSON](t, raw); got.ID != verA.ID {
			t.Errorf("replay confirmed another version: %s", raw)
		}
		me := getJSON[meJSON](t, o, "/api/subscriptions/me")
		if me.UploadsUsed != 1 || me.StorageUsedBytes != freeMaxFile {
			t.Errorf("me = uploads %d, storage %d; want 1 and %d", me.UploadsUsed, me.StorageUsedBytes, freeMaxFile)
		}
		if rm := getJSON[roomJSON](t, o, path(roomID, "")); len(rm.Versions) != 1 {
			t.Errorf("room has %d versions after a replayed confirm, want 1", len(rm.Versions))
		}
	})

	t.Run("заявленный размер не важен — важен файл в S3", func(t *testing.T) {
		o := owner.as(t)
		// Заявил 2 КБ, положил на байт больше предела файла.
		up := issueUpload(t, o, roomID, "big.wav", 2048)
		upload(t, s3Srv, up.UploadURL, freeMaxFile+1)
		raw, _ := o.want(http.MethodPost, path(roomID, "/versions"), "", http.StatusRequestEntityTooLarge, confirmed(up))
		if raw != `{"error":"file_too_large"}` {
			t.Fatalf("confirm oversized: body = %s, want file_too_large", raw)
		}
		// Отвергнутый файл убирается задачей transcoder-у.
		subject, data := lastJob(t, js)
		var del audio.FileDeleteJob
		if err := json.Unmarshal(data, &del); err != nil {
			t.Fatalf("job payload %s: %v", data, err)
		}
		if subject != audio.FileDeleteJobsSubject || len(del.Files) != 1 || del.Files[0].S3OriginalKey != "audio-original/"+up.AudioID+".wav" {
			t.Errorf("cleanup job = %s %s", subject, data)
		}
		if me := getJSON[meJSON](t, o, "/api/subscriptions/me"); me.UploadsUsed != 1 {
			t.Errorf("uploads_used = %d after a rejected file, want 1", me.UploadsUsed)
		}
	})

	t.Run("файл больше места, оставшегося по тарифу, не принимается", func(t *testing.T) {
		o := owner.as(t)
		verB = uploadAndConfirm(t, o, s3Srv, roomID, "mix-v2.mp3", freeMaxFile)
		if verB.SlotLabel != "B" || verB.Position != 2 {
			t.Errorf("version B = %+v, want slot B", verB)
		}
		raw, _ := o.want(http.MethodPost, path(roomID, "/versions/upload-url"),
			`{"file_name":"third.wav","file_size_bytes":2048}`, http.StatusForbidden)
		if raw != `{"error":"storage_limit_reached"}` {
			t.Errorf("third upload: body = %s, want storage_limit_reached", raw)
		}
	})

	t.Run("события аудио двигают статус версии", func(t *testing.T) {
		o, s, g := owner.as(t), stranger.as(t), guest.as(t)
		stream, download := "/api/versions/"+verA.ID+"/stream", "/api/versions/"+verA.ID+"/download"
		raw, _ := o.want(http.MethodGet, stream, "", http.StatusConflict)
		if raw != `{"error":"version_not_ready"}` {
			t.Errorf("stream before ready: body = %s, want version_not_ready", raw)
		}
		// Оригинал на месте с момента загрузки — скачать можно и до нарезки.
		o.want(http.MethodGet, download, "", http.StatusOK)

		audio.Processing(events, roomID, verA.ID, ownerID)
		waitUntil(t, "processing", func() bool { return version(t, o, roomID, verA.ID).ProcessingStatus == "processing" })

		audio.Ready(events, roomID, verA.ID, ownerID, "audio-stream/"+verA.ID+"/index.m3u8", 12.3456, -14.2)
		waitUntil(t, "ready", func() bool { return version(t, o, roomID, verA.ID).ProcessingStatus == "ready" })
		v := version(t, o, roomID, verA.ID)
		// lufs в базе REAL (float4): -14.2 возвращается как float64(float32(-14.2)).
		if v.DurationMS == nil || *v.DurationMS != 12346 ||
			v.Lufs == nil || *v.Lufs != float64(float32(-14.2)) {
			t.Errorf("version = duration %v, lufs %v; want 12346 ms and -14.2 LUFS", v.DurationMS, v.Lufs)
		}
		// Пиков волны в ответе больше нет: волна — файлы l0/l1/l2.bin в S3.
		if raw, _ := o.want(http.MethodGet, path(roomID, ""), "", http.StatusOK); strings.Contains(raw, "waveform_peaks") {
			t.Errorf("room response still carries waveform_peaks: %s", raw)
		}

		// Повторная доставка и поздний failed не откатывают готовую версию.
		audio.Failed(events, roomID, verA.ID, ownerID, audio.CodeCutFailed, "late")
		audio.Processing(events, roomID, verA.ID, ownerID)
		waitConsumed(t, js, audio.EventsStream, audioEventsDurable, lastSeq(t, js, audio.EventsStream))
		if v := version(t, o, roomID, verA.ID); v.ProcessingStatus != "ready" {
			t.Errorf("late events flipped status to %q, want ready", v.ProcessingStatus)
		}

		// Плеер: stream отвечает адресом плейлиста на стороне сервиса. Файлы
		// нарезки в плейлисте — относительные адреса: плеер разрешает их
		// относительно плейлиста, на stream/{file}, где сервис проверяет
		// доступ к каждому файлу и перенаправляет на подписанную ссылку S3.
		files := "/api/versions/" + verA.ID + "/stream/"
		raw, _ = o.want(http.MethodGet, stream, "", http.StatusOK)
		if raw != `{"url":"`+files+`index.m3u8"}` {
			t.Fatalf("stream = %s, want the service-side manifest address", raw)
		}
		s3.put("audio-stream/"+verA.ID+"/index.m3u8", []byte(manifest))
		s3.put("audio-stream/"+verA.ID+"/init.mp4", []byte("init"))
		s3.put("audio-stream/"+verA.ID+"/seg_001.m4s", []byte("segment"))

		// Плейлист уходит плееру как лежит в S3 (want обрезает пробелы по краям).
		raw, header := g.want(http.MethodGet, files+"index.m3u8", "", http.StatusOK)
		if raw != strings.TrimSpace(manifest) || header.Get("Content-Type") != "application/vnd.apple.mpegurl" {
			t.Errorf("manifest = %q (%s), want the playlist from S3 as is", raw, header.Get("Content-Type"))
		}

		status, location := g.redirect(files + "seg_001.m4s")
		u, err := url.Parse(location)
		switch {
		case err != nil:
			t.Fatalf("segment redirect = %q: %v", location, err)
		case status != http.StatusFound || u.Path != "/"+bucket+"/audio-stream/"+verA.ID+"/seg_001.m4s" || u.Query().Get("X-Amz-Signature") == "":
			t.Errorf("segment: status %d, link path %q; want 302 to a signed S3 link", status, u.Path)
		}
		if status, got := fetch(t, s3Srv, location); status != http.StatusOK || got != "segment" {
			t.Errorf("GET by the signed link: status %d, body %q; want 200 and the segment", status, got)
		}
		// Имя файла не может вывести за пределы папки версии.
		for _, name := range []string{"..%2Fsecret", "%2E%2E", "a%2Fb"} {
			raw, _ = g.want(http.MethodGet, files+name, "", http.StatusBadRequest)
			if raw != `{"error":"invalid_file"}` {
				t.Errorf("file %s: body = %s, want invalid_file", name, raw)
			}
		}
		g.want(http.MethodGet, "/api/versions/"+uuid.NewString()+"/stream/index.m3u8", "", http.StatusNotFound)
		raw, _ = g.want(http.MethodGet, "/api/versions/not-a-uuid/stream/index.m3u8", "", http.StatusBadRequest)
		if raw != `{"error":"invalid_version_id"}` {
			t.Errorf("bad version id: body = %s, want invalid_version_id", raw)
		}

		// Скачивание по умолчанию закрыто: оригинал — только владельцу.
		for _, c := range []*client{s, g} {
			raw, _ = c.want(http.MethodGet, download, "", http.StatusForbidden)
			if raw != `{"error":"download_disabled"}` {
				t.Errorf("guest download by default: body = %s, want download_disabled", raw)
			}
		}
		raw, _ = o.want(http.MethodGet, download, "", http.StatusOK)
		u, err = url.Parse(decode[linkJSON](t, raw).URL)
		if err != nil {
			t.Fatalf("download url: %v", err)
		}
		cd := u.Query().Get("response-content-disposition")
		if u.Path != "/"+bucket+"/audio-original/"+verA.ID+".wav" || u.Query().Get("X-Amz-Signature") == "" {
			t.Errorf("download url = %q, want signed link to the original", u)
		}
		if !strings.HasPrefix(cd, "attachment; filename=") || !strings.HasSuffix(cd, "mix.wav") {
			t.Errorf("download response-content-disposition = %q, want attachment named after the version", cd)
		}

		// Владелец открывает скачивание — гости качают; закрыл — снова нет.
		patch := path(roomID, "/versions/"+verA.ID)
		raw, _ = o.want(http.MethodPatch, patch, `{"allow_download":true}`, http.StatusOK)
		if !decode[versionJSON](t, raw).AllowDownload {
			t.Errorf("patch allow_download: body = %s, want allow_download true", raw)
		}
		raw, _ = g.want(http.MethodGet, download, "", http.StatusOK)
		if u, err = url.Parse(decode[linkJSON](t, raw).URL); err != nil || u.Path != "/"+bucket+"/audio-original/"+verA.ID+".wav" {
			t.Errorf("guest download after allow: %v (%s)", err, raw)
		}
		o.want(http.MethodPatch, patch, `{"allow_download":"yes"}`, http.StatusBadRequest)
		o.want(http.MethodPatch, patch, `{"allow_download":false}`, http.StatusOK)
		raw, _ = g.want(http.MethodGet, download, "", http.StatusForbidden)
		if raw != `{"error":"download_disabled"}` {
			t.Errorf("guest download after revoke: body = %s, want download_disabled", raw)
		}
		// Комната публичная: слушать может кто угодно.
		s.want(http.MethodGet, stream, "", http.StatusOK)
		g.want(http.MethodGet, stream, "", http.StatusOK)
	})

	t.Run("слоты меняются местами, слот вне лимита не выдаётся", func(t *testing.T) {
		o := owner.as(t)
		p := path(roomID, "/versions/")
		for _, tc := range []struct{ name, req, code string }{
			{"пустой patch", `{}`, "empty_patch"},
			{"метки нет в ряду A..Z", `{"slot_label":"AA"}`, "invalid_slot"},
			{"слот вне лимита Free", `{"slot_label":"C"}`, "invalid_slot"},
			{"пустое имя", `{"display_name":" "}`, "invalid_display_name"},
		} {
			raw, _ := o.want(http.MethodPatch, p+verA.ID, tc.req, http.StatusBadRequest)
			if raw != `{"error":"`+tc.code+`"}` {
				t.Errorf("%s: body = %s, want %s", tc.name, raw, tc.code)
			}
		}

		raw, _ := o.want(http.MethodPatch, p+verA.ID, `{"slot_label":"B","display_name":"Master"}`, http.StatusOK)
		if got := decode[versionJSON](t, raw); got.SlotLabel != "B" || got.Position != 2 || got.DisplayName != "Master" {
			t.Errorf("patched version = %s, want slot B named Master", raw)
		}
		if b := version(t, o, roomID, verB.ID); b.SlotLabel != "A" || b.Position != 1 {
			t.Errorf("version B after swap = %+v, want slot A", b)
		}
		// И обратно: версии снова на своих местах.
		raw, _ = o.want(http.MethodPatch, p+verA.ID, `{"slot_label":"A","display_name":"mix"}`, http.StatusOK)
		if got := decode[versionJSON](t, raw); got.SlotLabel != "A" || got.Position != 1 || got.DisplayName != "mix" {
			t.Errorf("patched version = %s, want slot A named mix", raw)
		}
		if b := version(t, o, roomID, verB.ID); b.SlotLabel != "B" || b.Position != 2 {
			t.Errorf("version B after swap back = %+v, want slot B", b)
		}
		raw, _ = o.want(http.MethodPatch, p+uuid.NewString(), `{"display_name":"x"}`, http.StatusNotFound)
		if raw != `{"error":"version_not_found"}` {
			t.Errorf("patch unknown version: body = %s, want version_not_found", raw)
		}
	})

	t.Run("комментарии: гость, пользователь и владелец", func(t *testing.T) {
		o, s, g := owner.as(t), stranger.as(t), guest.as(t)
		p := "/api/s/" + slug + "/comments"
		for _, tc := range []struct {
			name, req string
			status    int
			code      string
		}{
			{"версии нет", `{"version_id":"` + uuid.NewString() + `","timestamp_ms":1000,"body":"x","guest_name":"Bob"}`, http.StatusNotFound, "version_not_found"},
			{"битый id версии", `{"version_id":"mix","timestamp_ms":1000,"body":"x","guest_name":"Bob"}`, http.StatusBadRequest, "invalid_version_id"},
			{"таймкод за пределами трека", `{"version_id":"` + verA.ID + `","timestamp_ms":99999999,"body":"x","guest_name":"Bob"}`, http.StatusBadRequest, "invalid_timestamp"},
			{"гость без имени", `{"version_id":"` + verA.ID + `","timestamp_ms":1000,"body":"x"}`, http.StatusBadRequest, "invalid_guest_name"},
			{"пустой текст", `{"version_id":"` + verA.ID + `","timestamp_ms":1000,"body":"  ","guest_name":"Bob"}`, http.StatusBadRequest, "invalid_body"},
		} {
			raw, _ := g.want(http.MethodPost, p, tc.req, tc.status)
			if raw != `{"error":"`+tc.code+`"}` {
				t.Errorf("%s: body = %s, want %s", tc.name, raw, tc.code)
			}
		}

		posted := func(c *client, req string) commentJSON {
			raw, _ := c.want(http.MethodPost, p, req, http.StatusCreated)
			return decode[commentJSON](t, raw)
		}
		fromGuest := posted(g, `{"version_id":"`+verA.ID+`","timestamp_ms":5000,"body":"  Бас гудит\nна 5 секунде  ","guest_name":" Bob "}`)
		if str(fromGuest.GuestName) != "Bob" || fromGuest.AuthorID != nil || fromGuest.IsResolved || fromGuest.Body != "Бас гудит\nна 5 секунде" {
			t.Errorf("guest comment = %+v, want trimmed Bob, no author, unresolved", fromGuest)
		}
		fromUser := posted(s, `{"version_id":"`+verA.ID+`","timestamp_ms":6000,"body":"Проверю","guest_name":"Ignored"}`)
		if str(fromUser.AuthorID) != strangerID || fromUser.GuestName != nil {
			t.Errorf("user comment: author_id %s, guest_name %s; want %s and nil", str(fromUser.AuthorID), str(fromUser.GuestName), strangerID)
		}
		fromOwner := posted(o, `{"version_id":"`+verA.ID+`","timestamp_ms":7000,"body":"Поправлю"}`)

		if n := len(getJSON[[]commentJSON](t, g, p)); n != 3 {
			t.Errorf("list = %d comments, want 3", n)
		}
		if n := len(getJSON[[]commentJSON](t, g, p+"?version_id="+verA.ID)); n != 3 {
			t.Errorf("filtered list = %d comments, want 3", n)
		}
		if list := getJSON[[]commentJSON](t, g, p+"?version_id="+uuid.NewString()); list == nil || len(list) != 0 {
			t.Errorf("filtered list = %v, want []", list)
		}
		raw, _ := g.want(http.MethodGet, p+"?version_id=not-a-uuid", "", http.StatusBadRequest)
		if raw != `{"error":"invalid_version_id"}` {
			t.Errorf("bad filter: body = %s, want invalid_version_id", raw)
		}

		resolve := path(roomID, "/comments/"+fromGuest.ID+"/resolve")
		raw, _ = o.want(http.MethodPatch, resolve, `{"is_resolved":true}`, http.StatusOK)
		if !decode[commentJSON](t, raw).IsResolved {
			t.Errorf("resolve: body = %s, want is_resolved true", raw)
		}
		raw, _ = o.want(http.MethodPatch, resolve, `{}`, http.StatusBadRequest)
		if raw != `{"error":"is_resolved_required"}` {
			t.Errorf("resolve without flag: body = %s, want is_resolved_required", raw)
		}
		o.want(http.MethodPatch, resolve, `{"is_resolved":false}`, http.StatusOK)

		// Владелец удаляет любой комментарий, пользователь — только свой;
		// чужое от отсутствующего не отличается.
		del := path(roomID, "/comments/")
		o.want(http.MethodDelete, del+fromGuest.ID, "", http.StatusNoContent)
		raw, _ = o.want(http.MethodDelete, del+fromGuest.ID, "", http.StatusNotFound)
		if raw != `{"error":"comment_not_found"}` {
			t.Errorf("delete twice: body = %s, want comment_not_found", raw)
		}
		raw, _ = s.want(http.MethodDelete, del+fromOwner.ID, "", http.StatusNotFound)
		if raw != `{"error":"comment_not_found"}` {
			t.Errorf("stranger deletes owner's comment: body = %s, want comment_not_found", raw)
		}
		s.want(http.MethodDelete, del+fromUser.ID, "", http.StatusNoContent)
	})

	t.Run("публичные ручки ограничены по адресу", func(t *testing.T) {
		g := guest.as(t)
		// Счётчик с 127.0.0.1 уже накоплен подтестом о комментариях: пять
		// отклонённых заявок и три созданных комментария.
		if n, _ := rdb.Get(ctx, commentKey).Int(); n != 8 {
			t.Fatalf("comment counter = %d before the flood, want 8", n)
		}
		p := "/api/s/" + slug + "/comments"
		req := `{"version_id":"` + uuid.NewString() + `","timestamp_ms":0,"body":"spam","guest_name":"Bob"}`
		for i := 0; i < commentsPerMinute-8; i++ {
			// Заявка отвергается по делу (версии нет), но попытку списывает.
			raw, _ := g.want(http.MethodPost, p, req, http.StatusNotFound)
			if raw != `{"error":"version_not_found"}` {
				t.Fatalf("spam %d: body = %s, want version_not_found", i, raw)
			}
		}
		got, raw, header := g.call(http.MethodPost, p, req, nil)
		if got != http.StatusTooManyRequests || raw != `{"error":"too_many_requests"}` || header.Get("Retry-After") == "" {
			t.Errorf("11th comment: status %d, body %s, Retry-After %q; want 429 with Retry-After", got, raw, header.Get("Retry-After"))
		}
		// Окно кончилось (счётчик сброшен) — снова можно.
		rdb.Del(ctx, commentKey)
		g.want(http.MethodPost, p, req, http.StatusNotFound)
	})

	t.Run("ссылка с паролем: unlock, гостевой токен и смена пароля", func(t *testing.T) {
		o, s, g := owner.as(t), stranger.as(t), guest.as(t)
		view, p := "/api/s/"+slug, path(roomID, "")
		raw, _ := g.want(http.MethodGet, view, "", http.StatusOK)
		if rm := decode[roomJSON](t, raw); len(rm.Versions) != 2 || rm.Comments == nil || rm.Theme != "noir" {
			t.Errorf("public view = %d versions, comments nil = %v, theme %q; want 2 versions, a comments array and noir", len(rm.Versions), rm.Comments == nil, rm.Theme)
		}
		g.want(http.MethodGet, "/api/s/unknown-slug", "", http.StatusNotFound)
		raw, _ = g.want(http.MethodPost, view+"/unlock", `{"password":"1234"}`, http.StatusBadRequest)
		if raw != `{"error":"password_not_required"}` {
			t.Errorf("unlock public room: body = %s, want password_not_required", raw)
		}

		o.want(http.MethodPatch, p, `{"access_mode":"password"}`, http.StatusBadRequest) // без пароля
		o.want(http.MethodPatch, p, `{"access_mode":"password","password":"123"}`, http.StatusBadRequest)
		o.want(http.MethodPatch, p, `{"access_mode":"password","password":"open-sesame"}`, http.StatusOK)

		raw, _ = g.want(http.MethodGet, view, "", http.StatusUnauthorized)
		if raw != `{"error":"password_required"}` {
			t.Errorf("password room without token: body = %s, want password_required", raw)
		}
		raw, _ = g.want(http.MethodGet, "/api/versions/"+verA.ID+"/stream", "", http.StatusUnauthorized)
		if raw != `{"error":"password_required"}` {
			t.Errorf("stream in password room without token: body = %s, want password_required", raw)
		}
		raw, _ = g.want(http.MethodGet, "/api/versions/"+verA.ID+"/stream/index.m3u8", "", http.StatusUnauthorized)
		if raw != `{"error":"password_required"}` {
			t.Errorf("manifest in password room without token: body = %s, want password_required", raw)
		}
		raw, _ = s.want(http.MethodGet, view, "", http.StatusUnauthorized)
		if raw != `{"error":"password_required"}` {
			t.Errorf("another user in password room: body = %s, want password_required", raw)
		}
		o.want(http.MethodGet, view, "", http.StatusOK) // владельцу пароль не нужен

		raw, _ = g.want(http.MethodPost, view+"/unlock", `{"password":"open-sesame"}`, http.StatusOK)
		token := decode[struct {
			GuestToken string `json:"guest_token"`
			ExpiresIn  int    `json:"expires_in"`
		}](t, raw)
		if token.GuestToken == "" || token.ExpiresIn != 86400 {
			t.Errorf("unlock = %s, want guest token for 24h", raw)
		}
		for i := 0; i < unlockAttempts-1; i++ {
			raw, _ = g.want(http.MethodPost, view+"/unlock", `{"password":"wrong"}`, http.StatusUnauthorized)
			if raw != `{"error":"invalid_password"}` {
				t.Fatalf("wrong password: body = %s, want invalid_password", raw)
			}
		}
		// Шестая попытка с адреса не проходит даже с верным паролем.
		got, raw, header := g.call(http.MethodPost, view+"/unlock", `{"password":"open-sesame"}`, nil)
		if got != http.StatusTooManyRequests || raw != `{"error":"too_many_requests"}` || header.Get("Retry-After") == "" {
			t.Errorf("6th unlock: status %d, body %s, Retry-After %q; want 429 with Retry-After", got, raw, header.Get("Retry-After"))
		}
		rdb.Del(ctx, "rl:unlock:127.0.0.1:"+slug)

		bob := &client{t: t, base: srv.URL, token: token.GuestToken}
		bob.want(http.MethodGet, view, "", http.StatusOK)
		bob.want(http.MethodGet, "/api/versions/"+verA.ID+"/stream", "", http.StatusOK)
		raw, _ = bob.want(http.MethodGet, "/api/versions/"+verA.ID+"/stream/index.m3u8", "", http.StatusOK)
		if !strings.HasPrefix(raw, "#EXTM3U") {
			t.Errorf("guest manifest = %q, want the playlist", raw)
		}
		// Слушать может, скачать — нет: владелец скачивание не открывал.
		raw, _ = bob.want(http.MethodGet, "/api/versions/"+verA.ID+"/download", "", http.StatusForbidden)
		if raw != `{"error":"download_disabled"}` {
			t.Errorf("guest download in a password room: body = %s, want download_disabled", raw)
		}
		raw, _ = bob.want(http.MethodPost, view+"/comments", `{"version_id":"`+verA.ID+`","timestamp_ms":1000,"body":"Супер","guest_name":"Alice"}`, http.StatusCreated)
		if str(decode[commentJSON](t, raw).GuestName) != "Alice" {
			t.Errorf("guest token is not a user: comment = %s, want signed by Alice", raw)
		}

		// Смена пароля отзывает ранее выданные гостевые токены.
		o.want(http.MethodPatch, p, `{"password":"new-pass"}`, http.StatusOK)
		raw, _ = bob.want(http.MethodGet, view, "", http.StatusUnauthorized)
		if raw != `{"error":"password_required"}` {
			t.Errorf("old guest token after password change: body = %s, want password_required", raw)
		}

		// Private: гостям закрыто совсем, владельцу открыто.
		o.want(http.MethodPatch, p, `{"access_mode":"private","password":"x"}`, http.StatusBadRequest)
		o.want(http.MethodPatch, p, `{"access_mode":"private"}`, http.StatusOK)
		raw, _ = g.want(http.MethodGet, view, "", http.StatusForbidden)
		if raw != `{"error":"room_private"}` {
			t.Errorf("private room for guest: body = %s, want room_private", raw)
		}
		raw, _ = g.want(http.MethodPost, view+"/unlock", `{"password":"x"}`, http.StatusBadRequest)
		if raw != `{"error":"password_not_required"}` {
			t.Errorf("unlock private room: body = %s, want password_not_required", raw)
		}
		s.want(http.MethodGet, "/api/versions/"+verA.ID+"/stream", "", http.StatusForbidden)
		o.want(http.MethodGet, view, "", http.StatusOK)
		o.want(http.MethodGet, "/api/versions/"+verA.ID+"/stream", "", http.StatusOK)
	})

	t.Run("лимит загрузок Free не возвращается при удалении версий", func(t *testing.T) {
		o := owner.as(t)
		del := path(roomID, "/versions/")
		o.want(http.MethodDelete, del+verB.ID, "", http.StatusNoContent)
		if _, data := lastJob(t, js); !strings.Contains(string(data), verB.ID) {
			t.Errorf("delete version did not enqueue its file delete job: %s", data)
		}
		raw, _ := o.want(http.MethodDelete, del+verB.ID, "", http.StatusNotFound)
		if raw != `{"error":"version_not_found"}` {
			t.Errorf("delete twice: body = %s, want version_not_found", raw)
		}

		for used := 2; used < 6; used++ {
			v := uploadAndConfirm(t, o, s3Srv, roomID, "take.wav", 2048)
			if v.SlotLabel != "B" {
				t.Fatalf("new version got slot %s, want the freed B", v.SlotLabel)
			}
			o.want(http.MethodDelete, del+v.ID, "", http.StatusNoContent)
			if used == 2 {
				// Версию удалили, пока воркер «резал»: пришедшее после этого ready
				// должно поставить задачу на уборку её файлов.
				before := lastSeq(t, js, audio.JobsStream)
				audio.Ready(events, roomID, v.ID, ownerID, "audio-stream/"+v.ID+"/index.m3u8", 10, -10)
				waitUntil(t, "cleanup job for a deleted version", func() bool {
					if lastSeq(t, js, audio.JobsStream) <= before {
						return false
					}
					_, data := lastJob(t, js)
					var job audio.FileDeleteJob
					return json.Unmarshal(data, &job) == nil && len(job.Files) == 1 && job.Files[0].S3StreamPrefix == "audio-stream/"+v.ID
				})
			}
			if got := getJSON[meJSON](t, o, "/api/subscriptions/me").UploadsUsed; got != used+1 {
				t.Fatalf("uploads_used = %d after %d uploads; deletes must not refund", got, used+1)
			}
		}

		raw, _ = o.want(http.MethodPost, path(roomID, "/versions/upload-url"),
			`{"file_name":"seventh.wav","file_size_bytes":2048}`, http.StatusForbidden)
		if raw != `{"error":"upload_limit_reached"}` {
			t.Errorf("7th upload: body = %s, want upload_limit_reached", raw)
		}
	})

	t.Run("событие подписки замораживает и размораживает по тарифу", func(t *testing.T) {
		o, s, g := owner.as(t), stranger.as(t), guest.as(t)
		me := func() meJSON { return getJSON[meJSON](t, o, "/api/subscriptions/me") }
		purgeDate := func(versionID string) *time.Time {
			var at *time.Time
			if err := pool.QueryRow(ctx, `SELECT delete_scheduled_at FROM rooms.audio_versions WHERE id = $1`, versionID).Scan(&at); err != nil {
				t.Fatalf("purge date of %s: %v", versionID, err)
			}
			return at
		}
		base := time.Now().UTC().Add(-time.Minute).Truncate(time.Second)

		// Pro: до 50 комнат, 12 слотов, лимит загрузок не действует.
		natssub.PublishChanged(subs, ownerID, natssub.TierPro, base.Add(time.Second))
		waitUntil(t, "Pro", func() bool { return me().PlanTier == "pro" })
		if m := me(); m.MaxRooms != 50 || m.MaxVersions != 12 || m.MaxStorageBytes != 53687091200 ||
			m.MaxFileSizeBytes != 524288000 || m.UploadsUsed != 6 || m.MaxUploads != nil {
			t.Errorf("me on Pro = %+v", m)
		}
		raw, _ := o.want(http.MethodPost, "/api/rooms", `{"title":"Second","theme":"crimson"}`, http.StatusCreated)
		room2 := decode[roomJSON](t, raw)
		if room2.Theme != "crimson" {
			t.Errorf("second room theme = %q, want crimson", room2.Theme)
		}
		// Файл больше предела Free выдаётся без отказа.
		issueUpload(t, o, roomID, "long.wav", freeMaxFile+1)

		verC := uploadAndConfirm(t, o, s3Srv, room2.ID, "c.wav", freeMaxFile)
		verD := uploadAndConfirm(t, o, s3Srv, room2.ID, "d.wav", freeMaxFile)
		verE := uploadAndConfirm(t, o, s3Srv, room2.ID, "e.mp3", 2048)
		if verC.SlotLabel != "A" || verD.SlotLabel != "B" || verE.SlotLabel != "C" {
			t.Errorf("slots: c=%s d=%s e=%s, want A, B, C", verC.SlotLabel, verD.SlotLabel, verE.SlotLabel)
		}

		// Событие старше применённого тариф не откатывает.
		natssub.PublishChanged(subs, ownerID, natssub.TierFree, base)
		waitConsumed(t, js, natssub.EventsStream, subscriptionEventsDurable, lastSeq(t, js, natssub.EventsStream))
		if me().PlanTier != "pro" {
			t.Fatalf("stale Free event rolled the plan back")
		}

		// Free: одна активная комната — самая свежая, в ней две версии по месту.
		natssub.PublishChanged(subs, ownerID, natssub.TierFree, base.Add(3*time.Second))
		waitUntil(t, "Free", func() bool { return me().PlanTier == "free" })
		if m := me(); m.RoomsUsed != 1 || m.MaxUploads == nil || *m.MaxUploads != 6 {
			t.Errorf("me on Free again = %+v, want 1 active room and the upload limit back", m)
		}
		rooms := getJSON[[]roomJSON](t, o, "/api/rooms")
		if len(rooms) != 2 || rooms[0].ID != room2.ID || rooms[0].AccessStatus != "active" || rooms[1].AccessStatus != "frozen" || rooms[1].PlanTier != "free" {
			t.Errorf("rooms = %+v, want the newest active and the older one frozen on Free", rooms)
		}
		for _, v := range getJSON[roomJSON](t, o, path(room2.ID, "")).Versions {
			want := "active"
			if v.ID == verE.ID {
				want = "frozen"
			}
			if v.AccessStatus != want {
				t.Errorf("version %s access_status = %s, want %s", v.SlotLabel, v.AccessStatus, want)
			}
		}
		if purgeDate(verE.ID) == nil {
			t.Errorf("frozen version has no purge date")
		}
		// Версии замороженной комнаты замораживаются вместе с ней.
		if a := version(t, o, roomID, verA.ID); a.AccessStatus != "frozen" || purgeDate(verA.ID) == nil {
			t.Errorf("version of a frozen room: access_status %s, purge date %v; want frozen with a purge date", a.AccessStatus, purgeDate(verA.ID))
		}

		// Замороженное не отдаётся: ни вторую комнату, ни лишнюю версию; и лимит
		// загрузок Free действует снова.
		for _, tc := range []struct {
			method, p, code string
			status          int
		}{
			{http.MethodGet, "/api/versions/" + verA.ID + "/stream", "room_frozen", http.StatusPaymentRequired},
			{http.MethodGet, "/api/versions/" + verA.ID + "/stream/index.m3u8", "room_frozen", http.StatusPaymentRequired},
			{http.MethodGet, "/api/versions/" + verA.ID + "/download", "room_frozen", http.StatusPaymentRequired},
			{http.MethodPost, path(roomID, "/versions/upload-url"), "room_frozen", http.StatusForbidden},
			{http.MethodPost, path(room2.ID, "/versions/upload-url"), "upload_limit_reached", http.StatusForbidden},
			{http.MethodGet, "/api/versions/" + verE.ID + "/stream", "version_frozen", http.StatusPaymentRequired},
			{http.MethodGet, "/api/versions/" + verE.ID + "/stream/seg_000.m4s", "version_frozen", http.StatusPaymentRequired},
			{http.MethodGet, "/api/versions/" + verE.ID + "/download", "version_frozen", http.StatusPaymentRequired},
		} {
			raw, _ := o.want(tc.method, tc.p, `{"file_name":"x.wav","file_size_bytes":2048}`, tc.status)
			if raw != `{"error":"`+tc.code+`"}` {
				t.Errorf("%s %s: body = %s, want %s", tc.method, tc.p, raw, tc.code)
			}
		}
		// Гость видит только доступное: вторую комнату целиком, в ней — две версии.
		if rm := getJSON[roomJSON](t, g, "/api/s/"+room2.ShareSlug); len(rm.Versions) != 2 {
			t.Errorf("share view shows %d versions of a Free room, want 2", len(rm.Versions))
		}
		raw, _ = o.want(http.MethodGet, "/api/s/"+slug, "", http.StatusPaymentRequired)
		if raw != `{"error":"room_frozen"}` {
			t.Errorf("owner opens a frozen room by link: body = %s, want room_frozen", raw)
		}

		// Удаление версии освобождает место — замороженная версия возвращается.
		o.want(http.MethodDelete, path(room2.ID, "/versions/"+verD.ID), "", http.StatusNoContent)
		waitUntil(t, "refit after delete", func() bool { return version(t, o, room2.ID, verE.ID).AccessStatus == "active" })
		if purgeDate(verE.ID) != nil {
			t.Errorf("purge date survived the refit")
		}

		// Снова Pro: всё разморожено.
		natssub.PublishChanged(subs, ownerID, natssub.TierPro, base.Add(4*time.Second))
		waitUntil(t, "Pro again", func() bool {
			return me().PlanTier == "pro" && version(t, o, room2.ID, verE.ID).AccessStatus == "active" && getJSON[roomJSON](t, o, path(roomID, "")).AccessStatus == "active"
		})
		raw, _ = o.want(http.MethodGet, path(roomID, ""), "", http.StatusOK)
		if rm := decode[roomJSON](t, raw); rm.AccessStatus != "active" || rm.PlanTier != "pro" {
			t.Errorf("room = %s, want active Pro", raw)
		}
		o.want(http.MethodGet, "/api/versions/"+verA.ID+"/stream", "", http.StatusOK)
		if purgeDate(verA.ID) != nil || purgeDate(verE.ID) != nil {
			t.Errorf("purge dates survived the unfreeze")
		}

		// Тариф соседа не задет.
		if m := getJSON[meJSON](t, s, "/api/subscriptions/me"); m.PlanTier != "free" {
			t.Errorf("stranger plan = %s after owner's events, want free", m.PlanTier)
		}

		// Удаление комнаты ставит задачу на удаление файлов всех её версий.
		o.want(http.MethodDelete, path(room2.ID, ""), "", http.StatusNoContent)
		o.want(http.MethodGet, path(room2.ID, ""), "", http.StatusNotFound)
		subject, data := lastJob(t, js)
		var del audio.FileDeleteJob
		if err := json.Unmarshal(data, &del); err != nil {
			t.Fatalf("job payload %s: %v", data, err)
		}
		if subject != audio.FileDeleteJobsSubject || del.RoomID != room2.ID || len(del.Files) != 2 {
			t.Fatalf("room delete job = %s %s, want 2 files of the room", subject, data)
		}
		// Файлы — версий C и E (D удалена раньше), каждому — оригинал и нарезка.
		for _, want := range []string{verC.ID, verE.ID} {
			if !strings.Contains(string(data), "audio-original/"+want+".") || !strings.Contains(string(data), "audio-stream/"+want) {
				t.Errorf("room delete job lacks the files of version %s: %s", want, data)
			}
		}
	})

	t.Run("tmp: событие о смене тарифа через эндпоинт", func(t *testing.T) {
		o, s, g := owner.as(t), stranger.as(t), guest.as(t)
		admin := &client{t: t, base: srv.URL, token: adminToken(t)}
		const p = "/api/tmp/subscription-changed"
		toPro := `{"user_id":"` + strangerID + `","plan_tier":"pro"}`
		me := func() string { return getJSON[meJSON](t, s, "/api/subscriptions/me").PlanTier }

		// Только admin: пользователь получает 403, гость — 401; тариф не меняется.
		o.want(http.MethodPost, p, toPro, http.StatusForbidden)
		g.want(http.MethodPost, p, toPro, http.StatusUnauthorized)
		// Битое тело не доходит до NATS.
		raw, _ := admin.want(http.MethodPost, p, `{"user_id":"not-a-uuid","plan_tier":"pro"}`, http.StatusBadRequest)
		if raw != `{"error":"invalid_user_id"}` {
			t.Errorf("bad user: body = %s, want invalid_user_id", raw)
		}
		raw, _ = admin.want(http.MethodPost, p, `{"user_id":"`+strangerID+`","plan_tier":"enterprise"}`, http.StatusBadRequest)
		if raw != `{"error":"invalid_plan_tier"}` {
			t.Errorf("bad plan: body = %s, want invalid_plan_tier", raw)
		}

		// Ответ — само опубликованное событие.
		raw, _ = admin.want(http.MethodPost, p, toPro, http.StatusAccepted)
		var e natssub.Changed
		if err := json.Unmarshal([]byte(raw), &e); err != nil || e.Event != natssub.EventChanged || e.UserID != strangerID ||
			e.PlanTier != natssub.TierPro || e.UpdatedAt.IsZero() {
			t.Fatalf("response = %s, want the published subscription.changed event", raw)
		}
		waitUntil(t, "Pro by endpoint", func() bool { return me() == "pro" })
		admin.want(http.MethodPost, p, `{"user_id":"`+strangerID+`","plan_tier":"free"}`, http.StatusAccepted)
		waitUntil(t, "Free by endpoint", func() bool { return me() == "free" })
	})
}

// newTestDatabase создаёт пустую БД с применёнными миграциями и регистрирует
// её удаление по завершении теста.
func newTestDatabase(t *testing.T, ctx context.Context, dsn string) *pgxpool.Pool {
	t.Helper()

	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect %s: %v", dsn, err)
	}
	name := "rooms_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quoted := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+quoted); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = admin.Exec(ctx, "DROP DATABASE "+quoted+" WITH (FORCE)")
		admin.Close()
	})

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatalf("connect to %s: %v", name, err)
	}
	t.Cleanup(pool.Close)

	applyMigrations(t, ctx, pool)
	return pool
}

// applyMigrations применяет файлы migrations/*.up.sql по порядку версий —
// то же, что делает migrator в docker-compose.
func applyMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()

	files, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "migrations", "*.up.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find migrations: %v (found %d)", err, len(files))
	}
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire connection: %v", err)
	}
	defer conn.Release()

	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		// Простой протокол: команды файла уходят одним запросом, как у migrator.
		if _, err := conn.Conn().PgConn().Exec(ctx, string(sql)).ReadAll(); err != nil {
			t.Fatalf("apply %s: %v", f, err)
		}
	}
}
