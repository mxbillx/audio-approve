// Package config загружает конфигурацию transcoder из окружения.
// Общая инфраструктурная часть (S3, NATS, токены) живёт в pkg/config.
// Локально значения можно задать в .env — он читается, только если файл есть.
package config

import (
	"fmt"

	"github.com/mxbillx/audio-approve/pkg/config"
)

// Config — настройки transcoder: сервисная часть + общая инфраструктура.
type Config struct {
	// Port — внутренний HTTP-порт контейнера. Не окружение, а свойство
	// приложения: наружу compose публикует переменный TRANSCODER_PORT,
	// внутри контейнера порт всегда один и тот же.
	Port string `env:"PORT" envDefault:"8080"`
	// Workers — количество воркеров фоновой обработки.
	Workers int `env:"WORKERS" envDefault:"2"`

	config.Common
}

// Load читает .env (если есть), затем переменные окружения и валидирует результат.
func Load() (Config, error) {
	if err := config.LoadDotEnv(".env"); err != nil {
		return Config{}, fmt.Errorf("read .env: %w", err)
	}

	var cfg Config
	if err := config.Parse(&cfg); err != nil {
		return Config{}, err
	}
	if cfg.Workers < 1 {
		return Config{}, fmt.Errorf("WORKERS must be a positive integer, got %d", cfg.Workers)
	}
	return cfg, nil
}

// Addr возвращает адрес для http.Server.
func (c Config) Addr() string {
	return ":" + c.Port
}
