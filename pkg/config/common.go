package config

import (
	"net"
	"net/url"
)

// Common — инфраструктурная часть конфигурации, общая для всех сервисов
// монорепо: хранилище, NATS, Redis, Postgres, почта и общие токены. Сервис
// встраивает её в свой Config и добавляет только своё (порт, воркеры и т.п.).
type Common struct {
	// TranscodeToken — HMAC-ключ transcode JWT (pkg/token/transcode_token):
	// подписывает rooms, выдающий presigned URL загрузки, он же и проверяет
	// при подтверждении загрузки. Воркерам лимиты уходят уже внутри задачи.
	TranscodeToken string `env:"TRANSCODE_TOKEN,required"`
	// JWTToken — HMAC-ключ access, refresh и guest JWT (pkg/token): выдаёт auth
	// (access, refresh) и rooms (guest), проверяют сервисы, принимающие
	// пользовательские запросы.
	JWTToken string `env:"JWT_TOKEN,required"`
	// TrustProxy — сервис стоит за доверенным реверс-прокси (nginx, Caddy):
	// адрес клиента для rate limit берём из X-Real-IP / X-Forwarded-For, иначе
	// все клиенты сливаются в адрес прокси и лимит по IP становится общим.
	// Включать только когда до сервиса иначе как через прокси не достучаться:
	// эти заголовки клиент подделывает сам.
	TrustProxy bool `env:"TRUST_PROXY_HEADERS" envDefault:"false"`
	// S3 — параметры S3-совместимого хранилища (SeaweedFS локально,
	// Object Storage Cloud.ru в проде).
	S3 S3Config
	// NATS — параметры подключения к NATS для публикации событий.
	// Subjects событий и задач — не окружение, а константы в pkg/nats.
	NATS NATSConfig
	// Redis — параметры подключения к Redis (одноразовые коды и сессии входа,
	// rate limit публичных эндпоинтов).
	Redis RedisConfig
	// Postgres — параметры подключения к Postgres.
	Postgres PostgresConfig
	// Mail — параметры отправки почты (pkg/mail).
	Mail MailConfig
}

// S3Config — параметры подключения к S3 отдельными значениями.
type S3Config struct {
	Endpoint string `env:"S3_ENDPOINT,required"`
	// PublicEndpoint — адрес хранилища, доступный браузеру: им подписываются
	// presigned URL (подпись привязана к хосту). Локально клиент кладёт файл в
	// 127.0.0.1:8333, а не в seaweedfs:8333; пусто — тот же адрес, что Endpoint
	// (прод, где он один на всех).
	PublicEndpoint   string `env:"S3_PUBLIC_ENDPOINT"`
	AccessKey        string `env:"S3_ACCESS_KEY,required"`
	SecretKey        string `env:"S3_SECRET_KEY,required"`
	Bucket           string `env:"S3_BUCKET" envDefault:"bucket-wavesync"`
	Region           string `env:"S3_REGION" envDefault:"ru-central-1"` // регион SigV4; Cloud.ru требует ru-central-1
	UseSSL           bool   `env:"S3_USE_SSL" envDefault:"false"`
	AutoCreateBucket bool   `env:"S3_AUTO_CREATE_BUCKET" envDefault:"false"` // локальная разработка (SeaweedFS пустой): создать бакет + CORS для браузера (pkg/storage)
}

// NATSConfig — параметры подключения к NATS.
type NATSConfig struct {
	URL   string `env:"NATS_URL" envDefault:"nats://nats:4222"`
	Token string `env:"NATS_TOKEN,required"` // должен совпадать с --auth у сервиса nats
}

// RedisConfig — параметры подключения к Redis.
type RedisConfig struct {
	Addr     string `env:"REDIS_ADDR" envDefault:"redis:6379"`
	Password string `env:"REDIS_PASSWORD,required"` // должен совпадать с --requirepass у сервиса redis
	DB       int    `env:"REDIS_DB" envDefault:"0"`
}

// PostgresConfig — параметры подключения к Postgres отдельными значениями.
type PostgresConfig struct {
	Host     string `env:"POSTGRES_HOST" envDefault:"postgres"`
	Port     string `env:"POSTGRES_PORT" envDefault:"5432"`
	User     string `env:"POSTGRES_USER,required"`
	Password string `env:"POSTGRES_PASSWORD,required"`
	DB       string `env:"POSTGRES_DB,required"`
}

// MailConfig — параметры отправки почты, одинаковые для любого провайдера:
// отличается только формат запросов — его знает драйвер в pkg/mail.
// Обязательность полей тоже решает драйвер (проверяет при сборке в mail.New):
// console не требует ничего, smtp — SMTP_HOST/USER/PASSWORD,
// http — API_URL/API_KEY.
type MailConfig struct {
	Driver       string `env:"MAIL_DRIVER" envDefault:"console"` // console — письма в лог; smtp — любой SMTP-релей; http — API DashaMail
	APIURL       string `env:"MAIL_API_URL"`                     // базовый адрес API, например https://api.dashamail.com/v2
	APIKey       string `env:"MAIL_API_KEY"`
	SMTPHost     string `env:"MAIL_SMTP_HOST"`
	SMTPPort     int    `env:"MAIL_SMTP_PORT" envDefault:"465"` // 465 — TLS сразу, 587 — STARTTLS
	SMTPUser     string `env:"MAIL_SMTP_USER"`
	SMTPPassword string `env:"MAIL_SMTP_PASSWORD"`
	FromEmail    string `env:"MAIL_FROM_EMAIL" envDefault:"noreply@audioapprove.ru"`
	FromName     string `env:"MAIL_FROM_NAME" envDefault:"AudioApprove"`
}

// DSN собирает строку подключения postgres://... с sslmode=disable по умолчанию.
// Пароль экранируется, поэтому спецсимволы в нём допустимы.
func (p PostgresConfig) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     net.JoinHostPort(p.Host, p.Port),
		Path:     "/" + p.DB,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}
