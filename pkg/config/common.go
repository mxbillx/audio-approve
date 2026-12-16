package config

// Common — инфраструктурная часть конфигурации, общая для всех сервисов
// монорепо: хранилище, NATS и общие токены. Сервис встраивает её в свой
// Config и добавляет только своё (порт, воркеры и т.п.).
type Common struct {
	// UploadToken — HMAC-ключ upload JWT: подписывают сервисы, отдающие
	// загрузку, проверяет transcoder.
	UploadToken string `env:"UPLOAD_TOKEN,required"`
	// JWTToken — HMAC-ключ access JWT (pkg/jwt): выдаёт auth-quota,
	// проверяют сервисы, принимающие пользовательские запросы.
	JWTToken string `env:"JWT_TOKEN,required"`
	// S3 — параметры S3-совместимого хранилища (SeaweedFS локально,
	// Object Storage Cloud.ru в проде).
	S3 S3Config
	// NATS — параметры подключения к NATS для публикации событий.
	// Subjects событий и задач — не окружение, а константы в pkg/nats/audio.
	NATS NATSConfig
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
