package config

import (
	"net"
	"net/url"
)

// Common — инфраструктурная часть конфигурации, общая для всех сервисов
// монорепо: хранилище, NATS, Redis, Postgres и общие токены. Сервис
// встраивает её в свой Config и добавляет только своё (порт, воркеры и т.п.).
type Common struct {
	// UploadToken — HMAC-ключ upload JWT: подписывают сервисы, отдающие
	// загрузку, проверяет transcoder.
	UploadToken string `env:"UPLOAD_TOKEN,required"`
	// JWTToken — HMAC-ключ access JWT (pkg/token): выдаёт auth-quota,
	// проверяют сервисы, принимающие пользовательские запросы.
	JWTToken string `env:"JWT_TOKEN,required"`
	// S3 — параметры S3-совместимого хранилища (SeaweedFS локально,
	// Object Storage Cloud.ru в проде).
	S3 S3Config
	// NATS — параметры подключения к NATS для публикации событий.
	// Subjects событий и задач — не окружение, а константы в pkg/nats/audio.
	NATS NATSConfig
	// Redis — параметры подключения к Redis (например, бан использованных upload-токенов).
	Redis RedisConfig
	// Postgres — параметры подключения к Postgres.
	Postgres PostgresConfig
}

// S3Config — параметры подключения к S3 отдельными значениями.
type S3Config struct {
	Endpoint         string `env:"S3_ENDPOINT,required"`
	AccessKey        string `env:"S3_ACCESS_KEY,required"`
	SecretKey        string `env:"S3_SECRET_KEY,required"`
	Bucket           string `env:"S3_BUCKET" envDefault:"bucket-wavesync"`
	Region           string `env:"S3_REGION" envDefault:"ru-central-1"` // регион SigV4; Cloud.ru требует ru-central-1
	UseSSL           bool   `env:"S3_USE_SSL" envDefault:"false"`
	AutoCreateBucket bool   `env:"S3_AUTO_CREATE_BUCKET" envDefault:"false"` // локальная разработка (SeaweedFS пустой)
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
