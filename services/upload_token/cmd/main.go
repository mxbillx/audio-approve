// Тестовая утилита: выпускает upload-токен с фиксированными лимитами и
// печатает его в stdout. Конфиг — общий (config.Common из pkg/config),
// из него нужен только UploadToken. Запуск: task upload_token [ENV=prod].
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/mxbillx/audio-approve/pkg/config"
	uploadtoken "github.com/mxbillx/audio-approve/pkg/token/upload_token"
)

const (
	// maxUploadBytes — лимит размера загрузки (5 МиБ).
	maxUploadBytes = 5 << 20
	// maxDurationSec — лимит длительности аудио в секундах (5 минут).
	maxDurationSec = 5 * 60
	// ttl — время жизни токена (год).
	ttl = time.Minute * 10
)

func main() {
	var cfg config.Common
	if err := config.Parse(&cfg); err != nil {
		log.Fatal(err)
	}

	token, err := uploadtoken.GenerateUploadToken(cfg.UploadToken, maxUploadBytes, maxDurationSec, ttl)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(token)
}
