// Package lufs_checker измеряет интегрированную громкость (LUFS)
// аудиофайла через ffmpeg ebur128.
package lufs_checker

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// checkTimeout — жёсткий потолок на один запуск ffmpeg. ebur128 проходит
// весь файл: 30-минутный трек на слабом ядре считается заметно дольше
// пятиминутного, поэтому запас большой — как у нарезки.
const checkTimeout = 2 * time.Minute

// integratedRe ловит строку "I:         -14.2 LUFS" из summary ebur128.
var integratedRe = regexp.MustCompile(`I:\s+(-?\d+\.?\d*)\s+LUFS`)

// Checker измеряет LUFS через ffmpeg. Создаётся один раз на сервис.
type Checker struct{}

// NewChecker возвращает Checker.
func NewChecker() *Checker { return &Checker{} }

// Check возвращает интегрированную громкость src в LUFS.
func (c *Checker) Check(ctx context.Context, src string) (float64, error) {
	if src == "" {
		return 0, errors.New("src is empty")
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "ffmpeg",
		"-hide_banner", "-nostats",
		// Один поток на воркер: два воркера не должны драться за CPU.
		"-threads", "1",
		"-i", src,
		"-af", "ebur128", "-f", "null", "-",
	).CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("ffmpeg ebur128 failed: %w: %s", err, tail(string(out)))
	}

	// Итоговая громкость живёт только в секции Summary. Во всём выводе
	// регэксп поймал бы строку прогресса: до накопления гейта (первые
	// ~400 мс) ebur128 пишет туда I: -70.0 LUFS — пол измерения.
	_, summary, ok := strings.Cut(string(out), "Summary:")
	if !ok {
		return 0, fmt.Errorf("ebur128 summary not found in ffmpeg output: %s", tail(string(out)))
	}
	m := integratedRe.FindStringSubmatch(summary)
	if m == nil {
		return 0, fmt.Errorf("ebur128 summary not found in ffmpeg output: %s", tail(string(out)))
	}
	lufs, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, fmt.Errorf("parse LUFS %q: %w", m[1], err)
	}
	return lufs, nil
}

// tail — последние строки вывода ffmpeg: полный лог слишком большой.
func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 400 {
		return s
	}
	return "..." + s[len(s)-400:]
}
