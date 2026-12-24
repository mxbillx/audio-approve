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

// checkTimeout — жёсткий потолок на отдельный прогон ffmpeg (Check). В общем
// прогоне ffmpeg_worker громкость считается вместе с нарезкой под его
// потолком. ebur128 проходит весь файл: 30-минутный трек на слабом ядре
// считается заметно дольше пятиминутного, поэтому запас большой.
const checkTimeout = 2 * time.Minute

// ErrNoSummary — в логе ffmpeg нет итога ebur128: громкость не измерена.
var ErrNoSummary = errors.New("ebur128 summary not found in ffmpeg output")

// integratedRe ловит строку "I:         -14.2 LUFS" из summary ebur128.
var integratedRe = regexp.MustCompile(`I:\s+(-?\d+\.?\d*)\s+LUFS`)

// Checker измеряет LUFS через ffmpeg. Создаётся один раз на сервис.
type Checker struct{}

// NewChecker возвращает Checker.
func NewChecker() *Checker { return &Checker{} }

// Filter — измеряющая ветка фильтр-графа: звук проходит через ebur128
// насквозь без изменений, итог ffmpeg печатает в лог по концу потока
// (разбирает Parse). Ветка пишет в лог только итог: построчный прогресс
// ebur128 поднят до уровня verbose, чтобы не загромождать общий лог прогона.
func (c *Checker) Filter() string { return "ebur128=framelog=verbose" }

// OutputArgs — куда ветка отдаёт прошедший звук: никуда, результат в логе.
func (c *Checker) OutputArgs() []string { return []string{"-f", "null", "-"} }

// Check возвращает интегрированную громкость src в LUFS отдельным прогоном
// ffmpeg — когда нужен только этот показатель. Вместе с волной и нарезкой
// громкость считает один общий прогон (см. ffmpeg_worker).
func (c *Checker) Check(ctx context.Context, src string) (float64, error) {
	if src == "" {
		return 0, errors.New("src is empty")
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()

	args := append([]string{
		"-hide_banner", "-nostats",
		// Один поток на воркер: два воркера не должны драться за CPU.
		"-threads", "1",
		"-i", src,
		"-af", c.Filter(),
	}, c.OutputArgs()...)
	out, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("ffmpeg ebur128 failed: %w: %s", err, tail(string(out)))
	}
	return c.Parse(string(out))
}

// Parse вынимает интегрированную громкость из лога ffmpeg с ebur128.
func (c *Checker) Parse(log string) (float64, error) {
	// Итоговая громкость живёт только в секции Summary. Во всём выводе
	// регэксп поймал бы строку прогресса: до накопления гейта (первые
	// ~400 мс) ebur128 пишет туда I: -70.0 LUFS — пол измерения.
	_, summary, ok := strings.Cut(log, "Summary:")
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrNoSummary, tail(log))
	}
	m := integratedRe.FindStringSubmatch(summary)
	if m == nil {
		return 0, fmt.Errorf("%w: %s", ErrNoSummary, tail(summary))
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
