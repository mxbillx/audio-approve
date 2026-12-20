// stress — сценарный стресс-тест стека auth + rooms + transcoder. Запускается
// через task, чтобы секреты не попали в сессию:
//
//	ENV=dev  task stress -- --users 2 --pro 1     # проверка скрипта
//	ENV=prod task stress -- --users 50 --pro 40   # полный прогон
//
// Фазы (тайминги по умолчанию — как договорились):
//  1. Регистрация: -users пользователей, волнами по -batch каждые -batch-every.
//     Вход настоящий, по коду из письма: MAIL_DRIVER=console печатает коды в
//     логи auth, скрипт читает их из docker logs.
//  2. Через минуту после регистрации -pro случайных пользователей получают
//     тариф pro через временный эндпоинт tmp/subscription-changed, волнами
//     по -pro-batch каждые -pro-every (± -pro-jitter).
//  3. Все пользователи в течение -upload-window создают комнату и грузят
//     по одному файлу t<i>.mp3 (сгенерированы заранее, длительность 5–20 с):
//     upload-url → PUT в S3 → confirm → задача transcoder-у.
//  4. Скрипт ждёт, пока все версии станут ready (или failed), и печатает
//     сводку. -cleanup удаляет комнаты в конце (файлы из S3 убирает
//     transcoder по задаче file.delete).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	accesstoken "github.com/mxbillx/audio-approve/pkg/token/access_token"
)

// Хосты и порты: по умолчанию берутся из окружения (под sops exec-env их
// выставляет enc-файл нужного стека: dev 8082/8084, prod 8083/8085).
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

type config struct {
	authURL  string
	roomsURL string
	users    int
	pro      int
	// Регистрация: волнами по batch каждые batchEvery.
	batch      int
	batchEvery time.Duration
	// Повышение до pro: через proDelay после регистрации, волнами по proBatch
	// каждые proEvery с разбросом ±proJitter.
	proDelay  time.Duration
	proBatch  int
	proEvery  time.Duration
	proJitter time.Duration
	// Загрузка: все пользователи в течение uploadWindow, по perUser файлов
	// на пользователя (в одну комнату).
	perUser      int
	uploadWindow time.Duration
	readyTimeout time.Duration
	cleanup      bool
	filesDir     string
}

type user struct {
	idx    int
	email  string
	token  string // access-токен
	id     string // uuid из auth/me
	roomID string // одна комната на все загрузки пользователя
	// mu — барьер на создание комнаты: загрузки одного пользователя идут
	// параллельно, комнату создаёт первая горутина.
	mu sync.Mutex
}

func (u *user) authHeader() string { return "Bearer " + u.token }

var (
	// codeRe — код входа в тексте письма из логов console-драйвера.
	codeRe = regexp.MustCompile(`Ваш код входа: (\d{6})`)
	// logLineRe отделяет тело письма от служебных строк лога.
	logLineRe = regexp.MustCompile(`^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2} `)
	// Базы auth и rooms: выставляются в run из конфига.
	authBase  string
	roomsBase string
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "stress:", err)
		os.Exit(1)
	}
}

func run() error {
	authPort, roomsPort := envOr("AUTH_PORT", "8082"), envOr("ROOMS_PORT", "8084")
	cfg := &config{
		authURL:      "http://127.0.0.1:" + authPort,
		roomsURL:     "http://127.0.0.1:" + roomsPort,
		users:        50,
		pro:          40,
		batch:        0, // 0 — все пользователи сразу, волна одна
		batchEvery:   time.Second,
		proDelay:     10 * time.Second,
		proBatch:     0, // 0 — все повышения сразу
		proEvery:     time.Second,
		proJitter:    10 * time.Second,
		perUser:      2,
		uploadWindow: 10 * time.Second,
		readyTimeout: 5 * time.Minute,
	}
	flag.StringVar(&cfg.authURL, "auth", cfg.authURL, "база auth (по умолчанию из AUTH_PORT)")
	flag.StringVar(&cfg.roomsURL, "rooms", cfg.roomsURL, "база rooms (по умолчанию из ROOMS_PORT)")
	flag.IntVar(&cfg.users, "users", cfg.users, "сколько пользователей зарегистрировать")
	flag.IntVar(&cfg.pro, "pro", cfg.pro, "скольким из них включить pro")
	flag.IntVar(&cfg.batch, "batch", cfg.batch, "регистраций в волне (0 — все сразу)")
	flag.DurationVar(&cfg.batchEvery, "batch-every", cfg.batchEvery, "пауза между волнами регистрации")
	flag.DurationVar(&cfg.proDelay, "pro-delay", cfg.proDelay, "пауза после регистрации до включения pro")
	flag.IntVar(&cfg.proBatch, "pro-batch", cfg.proBatch, "повышений в волне (0 — все сразу)")
	flag.DurationVar(&cfg.proEvery, "pro-every", cfg.proEvery, "пауза между волнами повышения")
	flag.DurationVar(&cfg.proJitter, "pro-jitter", cfg.proJitter, "случайный сдвиг повышения ±")
	flag.IntVar(&cfg.perUser, "uploads-per-user", cfg.perUser, "загрузок на пользователя (все в одну комнату)")
	flag.DurationVar(&cfg.uploadWindow, "upload-window", cfg.uploadWindow, "за сколько времени все успевают начать загрузку")
	flag.DurationVar(&cfg.readyTimeout, "ready-timeout", cfg.readyTimeout, "сколько ждать нарезки всех версий")
	flag.BoolVar(&cfg.cleanup, "cleanup", false, "удалить комнаты в конце (файлы из S3 убирает transcoder)")
	flag.Parse()
	if cfg.pro > cfg.users {
		cfg.pro = cfg.users
	}
	authBase, roomsBase = cfg.authURL, cfg.roomsURL

	started := time.Now()
	files, err := generateFiles(cfg)
	if err != nil {
		return err
	}
	users := registerAll(cfg)
	if len(users) == 0 {
		return fmt.Errorf("никто не зарегистрировался")
	}

	// 2. Повышение до pro.
	if cfg.pro > 0 {
		upgradeAll(cfg, users)
	}

	// 3. Загрузка: случайный старт каждого внутри uploadWindow — кто-то сразу,
	// кто-то с интервалом.
	results := uploadAll(cfg, users, files)

	// 4. Дождаться нарезки и отчитаться.
	summary(cfg, users, results, started)

	if cfg.cleanup {
		cleanupRooms(users)
	}
	return nil
}

// --- HTTP-помощники -------------------------------------------------------

// 60 с, а не 15: PUT 2–3 МБ в S3 на слабом канале под нагрузкой дольше —
// клиентский таймаут показывал ложные «ошибки загрузки», хотя сервер и S3
// доводили дело до конца.
var httpc = &http.Client{Timeout: 60 * time.Second}

// call отправляет запрос и возвращает статус и тело. extra — заголовки
// сверх стандартных (например X-Forwarded-For для обхода лимитов по IP
// при TRUST_PROXY_HEADERS=true).
func call(method, url, body, token string, extra map[string]string) (int, string) {
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		return 0, err.Error()
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	for k, v := range extra {
		req.Header.Set(k, v)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	return resp.StatusCode, strings.TrimSpace(buf.String())
}

// randomIP — свой адрес для каждого пользователя: при TRUST_PROXY_HEADERS=true
// лимиты входа считают его IP, и 50 регистраций с одного адреса их не будят.
func randomIP() string {
	return fmt.Sprintf("10.%d.%d.%d", rand.Intn(255)+1, rand.Intn(255), rand.Intn(254)+1)
}

// --- Фаза 1: регистрация --------------------------------------------------

func registerAll(cfg *config) []*user {
	fmt.Printf("=== фаза 1: регистрация %d пользователей (по %d каждые %s)\n", cfg.users, cfg.batch, cfg.batchEvery)
	phaseStart := time.Now()
	users := make([]*user, cfg.users)
	for i := range users {
		users[i] = &user{idx: i + 1, email: fmt.Sprintf("stress-user-%d-%d@test.local", time.Now().Unix(), i+1)}
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, failed := 0, 0
	batch := cfg.batch
	if batch <= 0 { // 0 — все пользователи одной волной
		batch = cfg.users
	}
	for first := 0; first < cfg.users; first += batch {
		last := min(first+batch, cfg.users)
		waveStart := time.Now()
		for k, u := range users[first:last] {
			wg.Add(1)
			go func(k int, u *user) {
				defer wg.Done()
				// Лёгкий разгон внутри волны: не все запросы в одну миллисекунду.
				time.Sleep(time.Duration(k%10) * 200 * time.Millisecond)
				if err := registerOne(u); err != nil {
					mu.Lock()
					failed++
					mu.Unlock()
					fmt.Printf("  регистрация %s: %v\n", u.email, err)
				} else {
					mu.Lock()
					ok++
					mu.Unlock()
				}
			}(k, u)
		}
		wg.Wait()
		fmt.Printf("  волна %d-%d из %d: зарегистрировано %d, отказов %d\n", first+1, last, cfg.users, ok, failed)
		if rest := cfg.batchEvery - time.Since(waveStart); rest > 0 {
			time.Sleep(rest)
		}
	}
	if failed > 0 {
		fmt.Printf("!!! не зарегистрировались: %d\n", failed)
	}
	fmt.Printf("=== фаза 1 готова за %s (%d/%d)\n\n", round(time.Since(phaseStart)), ok, cfg.users)
	return users
}

// flushOnce — сброс лимитов выполняется один раз за прогон, при первом 429.
var flushOnce sync.Once

// retryAfterFlush выполняет запрос; при 429 один раз за прогон чистит
// лимиты в Redis (глобальный send-code — 100/сутки, три полных прогона
// его вырабатывают) и повторяет.
func retryAfterFlush(do func() (int, string), what string) (int, string, error) {
	status, body := do()
	if status != http.StatusTooManyRequests {
		return status, body, nil
	}
	var flushErr error
	flushOnce.Do(func() {
		fmt.Println("  429: сбрасываю лимиты rl:* в Redis и повторяю")
		flushErr = flushRateLimits()
	})
	if flushErr != nil {
		return status, body, fmt.Errorf("%s: %d (лимиты сбросить не вышло: %v)", what, status, flushErr)
	}
	status, body = do()
	if status == http.StatusTooManyRequests {
		return status, body, fmt.Errorf("%s: %d после сброса лимитов", what, status)
	}
	return status, body, nil
}

// flushRateLimits удаляет ключи rl:* в Redis стека (контейнер ищется по
// порту REDIS_PORT из окружения).
func flushRateLimits() error {
	name, err := containerByPort(envOr("REDIS_PORT", "6379"))
	if err != nil {
		return err
	}
	out, err := exec.Command("docker", "exec", name, "redis-cli", "--scan", "--pattern", "rl:*").CombinedOutput()
	if err != nil {
		return fmt.Errorf("scan: %v: %s", err, tailStr(string(out), 200))
	}
	keys := strings.Fields(string(out))
	if len(keys) == 0 {
		return nil
	}
	args := append([]string{"exec", name, "redis-cli", "del"}, keys...)
	if out, err := exec.Command("docker", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("del: %v: %s", err, tailStr(string(out), 200))
	}
	return nil
}

// registerOne: send-code -> код из логов auth -> verify-code -> auth/me.
func registerOne(u *user) error {
	xff := map[string]string{"X-Forwarded-For": randomIP()}
	status, _, err := retryAfterFlush(func() (int, string) {
		return call("POST", authBase+"/api/v1/auth/send-code", `{"email":"`+u.email+`"}`, "", xff)
	}, "send-code")
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("send-code: %d", status)
	}
	code, err := fetchCode(u.email)
	if err != nil {
		return err
	}
	status, body, err := retryAfterFlush(func() (int, string) {
		return call("POST", authBase+"/api/v1/auth/verify-code", `{"email":"`+u.email+`","code":"`+code+`"}`, "", xff)
	}, "verify-code")
	if err != nil {
		return err
	}
	var access struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal([]byte(body), &access); err != nil || access.AccessToken == "" {
		return fmt.Errorf("verify-code: нет access_token")
	}
	u.token = access.AccessToken
	status, body = call("GET", authBase+"/api/v1/auth/me", "", u.authHeader(), nil)
	if status != http.StatusOK {
		return fmt.Errorf("auth/me: %d %s", status, body)
	}
	var me struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &me); err != nil || me.ID == "" {
		return fmt.Errorf("auth/me: нет id")
	}
	u.id = me.ID
	return nil
}

// fetchCode ищет письмо с кодом в логах auth (MAIL_DRIVER=console).
func fetchCode(email string) (string, error) {
	name, err := containerByPort(envOr("AUTH_PORT", "8082"))
	if err != nil {
		return "", err
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		// docker logs пишет в stderr — читаем оба потока.
		out, err := exec.Command("docker", "logs", "--since", "2m", "--tail", "300", name).CombinedOutput()
		if err == nil {
			if code := findCode(string(out), email); code != "" {
				return code, nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return "", fmt.Errorf("код для %s не найден в логах auth (MAIL_DRIVER=console?)", email)
}

// findCode: строка "mail: to=<email> ..." и ниже — тело письма с кодом.
func findCode(logs, email string) string {
	lines := strings.Split(logs, "\n")
	for i, line := range lines {
		if !strings.Contains(line, "mail: to="+email+" ") {
			continue
		}
		// Тело письма — до следующей записи лога, но хватает и первых строк.
		for _, next := range lines[i+1 : min(i+6, len(lines))] {
			if logLineRe.MatchString(next) {
				break
			}
			if m := codeRe.FindStringSubmatch(next); m != nil {
				return m[1]
			}
		}
	}
	return ""
}

// --- Фаза 2: повышение до pro --------------------------------------------

func upgradeAll(cfg *config, users []*user) {
	time.Sleep(cfg.proDelay)
	fmt.Printf("=== фаза 2: pro для %d пользователей (по %d каждые %s ±%s)\n", cfg.pro, cfg.proBatch, cfg.proEvery, cfg.proJitter)

	admin, err := adminToken()
	if err != nil {
		fmt.Printf("!!! повышение пропущено: %v\n", err)
		return
	}
	rand.Shuffle(len(users), func(i, j int) { users[i], users[j] = users[j], users[i] })
	picked := users[:cfg.pro]

	var mu sync.Mutex
	ok, failed := 0, 0
	var wg sync.WaitGroup
	proBatch := cfg.proBatch
	if proBatch <= 0 { // 0 — все повышения одной волной
		proBatch = len(picked)
	}
	for first := 0; first < len(picked); first += proBatch {
		last := min(first+proBatch, len(picked))
		waveStart := time.Now()
		for _, u := range picked[first:last] {
			wg.Add(1)
			go func(u *user) {
				defer wg.Done()
				// Случайный сдвиг внутри волны: выдача подписок размазывается
				// на ±proJitter, а не бьёт одной миллисекундой.
				time.Sleep(time.Duration(rand.Int63n(int64(2*cfg.proJitter))) - cfg.proJitter)
				body := `{"user_id":"` + u.id + `","plan_tier":"pro"}`
				status, resp := call("POST", cfg.roomsURL+"/api/v1/tmp/subscription-changed", body, admin, nil)
				mu.Lock()
				defer mu.Unlock()
				if status == http.StatusAccepted {
					ok++
					return
				}
				failed++
				fmt.Printf("  pro для %s: %d %s\n", u.email, status, resp)
			}(u)
		}
		wg.Wait()
		fmt.Printf("  волна %d-%d из %d: повышено %d, отказов %d\n", first+1, last, len(picked), ok, failed)
		if rest := cfg.proEvery - time.Since(waveStart); rest > 0 {
			time.Sleep(rest)
		}
	}
	if failed > 0 {
		fmt.Printf("!!! не повышены: %d\n", failed)
	}
	fmt.Println()
}

// adminToken — access-токен роли admin из общего ключа JWT_TOKEN: эндпоинт
// tmp/subscription-changed проверяет только подпись и роль.
func adminToken() (string, error) {
	secret := os.Getenv("JWT_TOKEN")
	if secret == "" {
		return "", fmt.Errorf("JWT_TOKEN пуст — запускай через task stress")
	}
	token, err := accesstoken.Generate(secret, uuid.NewString(), accesstoken.RoleAdmin)
	if err != nil {
		return "", fmt.Errorf("mint admin token: %w", err)
	}
	return "Bearer " + token, nil
}

// --- Фаза 3: загрузка -----------------------------------------------------

type uploadResult struct {
	u         *user
	name      string // имя файла на стороне сервиса: t1, t2, ...
	verID     string
	err       string
	startedAt time.Time
	readyAt   time.Time
	status    string // финальный processing_status версии
}

func uploadAll(cfg *config, users []*user, files []string) []*uploadResult {
	total := len(users) * cfg.perUser
	fmt.Printf("=== фаза 3: %d загрузок (по %d на пользователя) в течение %s\n", total, cfg.perUser, cfg.uploadWindow)
	results := make([]*uploadResult, total)
	var wg sync.WaitGroup
	n := 0
	for _, u := range users {
		for j := 0; j < cfg.perUser; j++ {
			wg.Add(1)
			go func(i int, u *user, file string) {
				defer wg.Done()
				// Разбег старта в пределах окна; 0 — все грузят сразу, без паузы.
				if cfg.uploadWindow > 0 {
					time.Sleep(time.Duration(rand.Int63n(int64(cfg.uploadWindow))))
				}
				results[i] = uploadOne(u, fmt.Sprintf("t%d", i+1), file)
				if results[i] != nil && results[i].err != "" {
					fmt.Printf("  загрузка %s (%s): %s\n", u.email, results[i].name, results[i].err)
				}
			}(n, u, files[n%len(files)])
			n++
		}
	}
	wg.Wait()
	done := 0
	for _, r := range results {
		if r != nil && r.err == "" {
			done++
		}
	}
	fmt.Printf("=== фаза 3 готова: загружено %d/%d\n\n", done, total)
	return results
}

// uploadOne: комната (у пользователя одна на все загрузки) -> upload-url ->
// PUT в S3 -> confirm.
func uploadOne(u *user, name, file string) *uploadResult {
	r := &uploadResult{u: u, name: name, startedAt: time.Now()}
	fail := func(format string, args ...any) *uploadResult {
		r.err = fmt.Sprintf(format, args...)
		return r
	}

	// Комната у пользователя одна на все загрузки, но загрузки идут параллельно:
	// без мьютекса обе горутины видят «комнаты нет» и создают две, и токен
	// одной уходит в комнату другой — confirm отвечает 403 forbidden.
	u.mu.Lock()
	if u.roomID == "" {
		status, body := call("POST", roomsBase+"/api/v1/rooms", `{"title":"Stress `+fmt.Sprint(u.idx)+`"}`, u.authHeader(), nil)
		if status != http.StatusCreated {
			u.mu.Unlock()
			return fail("create room: %d %s", status, body)
		}
		var room struct {
			ID string `json:"id"`
		}
		json.Unmarshal([]byte(body), &room)
		u.roomID = room.ID
	}
	roomID := u.roomID
	u.mu.Unlock()

	st, err := os.Stat(file)
	if err != nil {
		return fail("file: %v", err)
	}
	req := fmt.Sprintf(`{"file_name":"%s%s","file_size_bytes":%d,"display_name":"%s"}`, name, filepath.Ext(file), st.Size(), name)
	status, body := call("POST", roomsBase+"/api/v1/rooms/"+roomID+"/versions/upload-url", req, u.authHeader(), nil)
	if status != http.StatusOK {
		return fail("upload-url: %d %s", status, body)
	}
	var pre struct {
		UploadURL      string `json:"upload_url"`
		TranscodeToken string `json:"transcode_token"`
	}
	if err := json.Unmarshal([]byte(body), &pre); err != nil {
		return fail("upload-url body: %v", err)
	}

	// PUT идёт напрямую в S3 по подписанной ссылке — без Authorization.
	status, body = putFile(pre.UploadURL, file)
	if status != http.StatusOK {
		return fail("s3 put: %d %s", status, body)
	}

	// Токен подтверждения уходит заголовком, не телом.
	status, body = call("POST", roomsBase+"/api/v1/rooms/"+roomID+"/versions", "{}", u.authHeader(),
		map[string]string{"X-Transcode-Token": pre.TranscodeToken})
	if status != http.StatusCreated {
		return fail("confirm: %d %s", status, body)
	}
	var ver struct {
		ID string `json:"id"`
	}
	json.Unmarshal([]byte(body), &ver)
	r.verID = ver.ID
	return r
}

func putFile(url, file string) (int, string) {
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, err.Error()
	}
	req, err := http.NewRequest("PUT", url, bytes.NewReader(data))
	if err != nil {
		return 0, err.Error()
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	return resp.StatusCode, strings.TrimSpace(buf.String())
}

// --- Фаза 4: ожидание и сводка --------------------------------------------

func summary(cfg *config, users []*user, results []*uploadResult, started time.Time) {
	fmt.Printf("=== фаза 4: жду нарезку (до %s)\n", cfg.readyTimeout)
	deadline := time.Now().Add(cfg.readyTimeout)
	// Ждём по комнатам, а не по версиям: у пользователя все загрузки в одной
	// комнате, один GET отвечает за все его версии.
	pending := map[string][]*uploadResult{} // room_id -> незавершённые результаты
	for _, r := range results {
		if r != nil && r.err == "" && r.verID != "" {
			pending[r.u.roomID] = append(pending[r.u.roomID], r)
		}
	}
	for len(pending) > 0 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		for roomID, rs := range pending {
			status, body := call("GET", roomsBase+"/api/v1/rooms/"+roomID, "", rs[0].u.authHeader(), nil)
			if status != http.StatusOK {
				continue
			}
			var room struct {
				Versions []struct {
					ID               string `json:"id"`
					ProcessingStatus string `json:"processing_status"`
				} `json:"versions"`
			}
			if json.Unmarshal([]byte(body), &room) != nil {
				continue
			}
			state := map[string]string{}
			for _, v := range room.Versions {
				state[v.ID] = v.ProcessingStatus
			}
			var still []*uploadResult
			for _, r := range rs {
				st := state[r.verID]
				switch st {
				case "", "pending", "processing": // ещё в работе или задача в очереди
					still = append(still, r)
					continue
				}
				r.status = st
				if st == "ready" {
					r.readyAt = time.Now()
				}
			}
			if len(still) == 0 {
				delete(pending, roomID)
			} else {
				pending[roomID] = still
			}
		}
	}
	for _, rs := range pending {
		for _, r := range rs { // не дождались
			r.status = "timeout"
		}
	}

	ready, failed, stuck := 0, 0, 0
	var cuts []time.Duration
	for _, r := range results {
		switch {
		case r == nil || r.err != "":
			failed++
		case r.status == "ready":
			ready++
			cuts = append(cuts, r.readyAt.Sub(r.startedAt))
		case r.status == "timeout":
			stuck++
		default:
			failed++
			fmt.Printf("  %s (%s): статус %s\n", r.u.email, r.name, r.status)
		}
	}
	sort.Slice(cuts, func(i, j int) bool { return cuts[i] < cuts[j] })
	registered := 0
	for _, u := range users {
		if u.token != "" {
			registered++
		}
	}
	q := func(p float64) string {
		if len(cuts) == 0 {
			return "-"
		}
		return round(cuts[int(float64(len(cuts)-1)*p)])
	}
	fmt.Printf(`
=== сводка (весь прогон %s)
  зарегистрировано: %d/%d
  файлов загружено: %d/%d
  нарезано (ready): %d
  нарезка: медиана %s, p95 %s, максимум %s
  ошибок загрузки: %d, не дождались нарезки: %d
`, round(time.Since(started)), registered, cfg.users, len(results)-failed, len(results),
		ready, q(0.5), q(0.95), q(1), failed, stuck)
}

// --- уборка ---------------------------------------------------------------

func cleanupRooms(users []*user) {
	fmt.Println("=== уборка: удаляю комнаты (файлы из S3 уберёт transcoder)")
	var wg sync.WaitGroup
	for _, u := range users {
		if u.roomID == "" {
			continue
		}
		wg.Add(1)
		go func(u *user) {
			defer wg.Done()
			call("DELETE", roomsBase+"/api/v1/rooms/"+u.roomID, "", u.authHeader(), nil)
		}(u)
	}
	wg.Wait()
}

// --- файлы и docker-помощники ---------------------------------------------

// generateFiles создаёт во временном каталоге пул mp3 (не больше 12 — файлы
// переиспользуются между загрузками, у каждой своё имя t<i>.mp3): тон 440 Гц
// 5–20 с. Генерирует ffmpeg из образа transcoder (на хосте ffmpeg не нужен;
// важно --entrypoint: у образа ENTRYPOINT ./transcoder). Если образа нет —
// fallback на самописный WAV, сценарий тот же.
func generateFiles(cfg *config) ([]string, error) {
	// /tmp, а не TMPDIR macOS (/var/folders): Docker Desktop подвисает на
	// bind-mount каталогов вне списка file sharing.
	base := "/tmp"
	if _, err := os.Stat(base); err != nil {
		base = os.TempDir()
	}
	dir, err := os.MkdirTemp(base, "aa-stress-*")
	if err != nil {
		return nil, err
	}
	cfg.filesDir = dir
	total := cfg.users * cfg.perUser
	if total > 12 {
		total = 12
	}
	image, imgErr := transcoderImage()
	fmt.Printf("=== файлы: %d штук в %s (ffmpeg: %v)\n", total, dir, imgErr == nil)
	files := make([]string, total)
	for i := range files {
		// 2:30–3:30: длиннее лимита, за который успевает разогнаться очередь,
		// но внутри лимита файла и длительности Free (5 мин).
		dur := time.Duration(150+rand.Intn(61)) * time.Second
		name := fmt.Sprintf("t%d.mp3", i+1)
		if imgErr == nil {
			files[i] = encodeMP3(dir, name, dur, image)
			if files[i] != "" {
				continue
			}
		}
		wav := filepath.Join(dir, fmt.Sprintf("t%d.wav", i+1))
		if err := os.WriteFile(wav, toneWAV(dur), 0o644); err != nil {
			return nil, err
		}
		files[i] = wav
	}
	return files, nil
}

// encodeMP3 генерирует один mp3: ffmpeg из образа transcoder, вход —
// синус lavfi заданной длительности. Возвращает путь или "" при неудаче
// (тогда вызывающий берёт fallback).
func encodeMP3(dir, name string, dur time.Duration, image string) string {
	secs := dur.Seconds()
	// -t на выходе — страховка: даже если вход почему-то бесконечный,
	// ffmpeg сам остановится через secs и не зависнет навечно.
	// Таймаут контейнера (60 с, нарезка 3 мин mp3 занимает секунды) — вторая.
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "run", "--rm", "--entrypoint", "ffmpeg",
		"-v", dir+":/work", "-w", "/work", image,
		"-y", "-nostdin", "-loglevel", "error", "-f", "lavfi",
		"-i", fmt.Sprintf("sine=frequency=440:duration=%.2f", secs),
		"-t", fmt.Sprintf("%.2f", secs),
		"-codec:a", "libmp3lame", "-b:a", "96k", name)
	var errBuf bytes.Buffer
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		fmt.Printf("  ffmpeg (%s): %v: %s\n", name, err, tailStr(errBuf.String(), 200))
		return ""
	}
	if !fileAtLeast(filepath.Join(dir, name), 1024) {
		fmt.Printf("  ffmpeg (%s): файл пустой\n", name)
		return ""
	}
	return filepath.Join(dir, name)
}

// tailStr — последние n символов строки (для коротких сообщений об ошибке).
func tailStr(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

// fileAtLeast сообщает, что файла хватает хотя бы на заголовок.
func fileAtLeast(path string, min int64) bool {
	st, err := os.Stat(path)
	return err == nil && st.Size() >= min
}

// toneWAV — моно 16 бит 22.05 кГц, синус 440 Гц. Fallback без ffmpeg.
func toneWAV(dur time.Duration) []byte {
	const rate = 22050
	if dur < time.Second {
		dur = time.Second
	}
	n := int(float64(rate) * dur.Seconds())
	data := make([]byte, 44+2*n)
	copy(data[0:4], "RIFF")
	putLE32(data[4:], uint32(36+2*n))
	copy(data[8:12], "WAVE")
	copy(data[12:16], "fmt ")
	putLE32(data[16:], 16)
	putLE16(data[20:], 1)      // PCM
	putLE16(data[22:], 1)      // моно
	putLE32(data[24:], rate)   // Гц
	putLE32(data[28:], rate*2) // байт/с
	putLE16(data[32:], 2)      // байт на блок
	putLE16(data[34:], 16)     // бит на отсчёт
	copy(data[36:40], "data")
	putLE32(data[40:], uint32(2*n))
	for i := 0; i < n; i++ {
		sample := int32(20000 * math.Sin(2*math.Pi*440*float64(i)/rate))
		putLE16(data[44+2*i:], uint16(sample))
	}
	return data
}

func putLE16(b []byte, v uint16) { b[0], b[1] = byte(v), byte(v>>8) }
func putLE32(b []byte, v uint32) {
	b[0], b[1], b[2], b[3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
}

// transcoderImage находит локальный образ transcoder — в нём есть ffmpeg.
func transcoderImage() (string, error) {
	out, err := exec.Command("docker", "images", "--format", "{{.Repository}}:{{.Tag}}").CombinedOutput()
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "-transcoder:") {
			return strings.TrimSpace(line), nil
		}
	}
	return "", fmt.Errorf("образ transcoder не найден (сначала task up)")
}

// containerByPort — имя контейнера, публикующего порт (auth, redis).
func containerByPort(port string) (string, error) {
	out, err := exec.Command("docker", "ps", "--format", "{{.Names}}\t{{.Ports}}").CombinedOutput()
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, ":"+port+"->") {
			return strings.Fields(line)[0], nil
		}
	}
	return "", fmt.Errorf("контейнер с портом %s не найден", port)
}

// --- мелочи ----------------------------------------------------------------

func round(d time.Duration) string {
	d = d.Round(time.Second)
	if d < time.Minute {
		return d.String()
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}
