// Package config загружает конфигурацию rooms из окружения.
// Общая инфраструктурная часть (S3, NATS, Redis, Postgres, токены) живёт в
// pkg/config. Локально значения можно задать в .env — он читается, только
// если файл есть.
package config

import (
	"fmt"
	"strconv"

	"github.com/mxbillx/audio-approve/pkg/config"
)

// Config — настройки rooms: сервисная часть + общая инфраструктура.
type Config struct {
	// Port — внутренний HTTP-порт контейнера. Не окружение, а свойство
	// приложения: наружу compose публикует переменный ROOMS_PORT,
	// внутри контейнера порт всегда один и тот же.
	Port string `env:"PORT" envDefault:"8080"`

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
	if _, err := strconv.Atoi(cfg.Port); err != nil {
		return Config{}, fmt.Errorf("PORT must be an integer, got %q", cfg.Port)
	}
	return cfg, nil
}

// Addr возвращает адрес для http.Server.
func (c Config) Addr() string {
	return ":" + c.Port
}
