// Package peak_generator считает волну (waveform) аудиофайла: аудио
// декодируется ffmpeg'ом в моно PCM 8 кГц и режется на точки по 10 мс, для
// каждой берутся пик, среднеквадратичная громкость и частотный цвет. Из точек
// собираются три уровня детализации — 100, 10 и 2 точки в секунду.
package waveform_generator

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"
)

const (
	// sampleRate — частота декодирования (моно): 8 кГц достаточно для волны,
	// полоса High тянется от 1600 Гц до Найквиста (4 кГц).
	sampleRate = 8000
	// pipeBufSize — размер буфера чтения stdout ffmpeg'а.
	pipeBufSize = 32 * 1024
	// waitDelay — сколько дать ffmpeg'у на завершение после закрытия pipe.
	waitDelay = 5 * time.Second
)

// ErrPCM — поток PCM из ffmpeg оборвался или не читается: волна неполная.
var ErrPCM = errors.New("read pcm from ffmpeg")

// Generator считает волну через ffmpeg. Создаётся один раз на сервис.
type Generator struct{}

// NewGenerator возвращает Generator.
func NewGenerator() *Generator { return &Generator{} }

// Filter — ветка фильтр-графа, готовящая звук для волны: моно 8 кГц s16.
func (g *Generator) Filter() string {
	return fmt.Sprintf("aformat=sample_fmts=s16:sample_rates=%d:channel_layouts=mono", sampleRate)
}

// OutputArgs — куда ветка отдаёт звук: сырой PCM в stdout.
func (g *Generator) OutputArgs() []string { return []string{"-f", "s16le", "pipe:1"} }

// GenerateWaveform возвращает волну аудио отдельным прогоном ffmpeg — когда
// нужна только волна. Вместе с громкостью и нарезкой её считает один общий
// прогон (см. ffmpeg_worker).
func (g *Generator) GenerateWaveform(ctx context.Context, inputPath string) (*Waveform, error) {
	if inputPath == "" {
		return nil, errors.New("input path is empty")
	}

	args := append([]string{
		"-v", "error",
		// Один поток на воркер: два воркера не должны драться за CPU.
		"-threads", "1",
		"-i", inputPath,
		"-af", g.Filter(),
	}, g.OutputArgs()...)
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	// Не оставлять ffmpeg-а зависать вечно, если труба закрылась раньше времени.
	cmd.WaitDelay = waitDelay

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	var stderr io.ReadCloser // собираем stderr для диагностики ошибки
	if stderr, err = cmd.StderrPipe(); err != nil {
		return nil, fmt.Errorf("stderr pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start ffmpeg: %w", err)
	}
	stderrCh := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(stderr)
		stderrCh <- string(data)
	}()

	// PCM читаем сразу и без пауз: ffmpeg блокируется на записи в трубу,
	// пока её не читают.
	wave, readErr := g.WaveformFromPCM(stdout)

	// Статус выхода — единственный источник истины об ошибке; stderr из
	// горутины — только диагностика. Дождаться горутину нужно в любом
	// случае: она дочитывает stderr, и без её результата Wait может
	// завершиться раньше, чем труба опустеет.
	waitErr := cmd.Wait()
	stderrText := <-stderrCh
	if waitErr == nil {
		waitErr = readErr
	}
	if waitErr != nil {
		return nil, fmt.Errorf("ffmpeg waveform failed: %w: %s", waitErr, tail(stderrText))
	}
	return wave, nil
}

// WaveformFromPCM считает волну из сырого PCM — моно s16le на частоте
// sampleRate, каким звук отдаёт ветка Filter. Пик и rms — доли от 0 dBFS,
// без автонормализации. Точки привязаны ко времени (10 мс), а не к длительности
// трека: сколько звука пришло, столько и посчитано.
func (g *Generator) WaveformFromPCM(r io.Reader) (*Waveform, error) {
	acc := newWaveAcc()

	// Читаем сырой s16le PCM. Read может вернуть нечётное число байт —
	// непарный байт переносим на следующий вызов.
	buf := make([]byte, pipeBufSize)
	var carry byte
	var haveCarry bool
	for {
		n, readErr := r.Read(buf)
		i := 0
		if haveCarry && n > 0 {
			acc.add(sample(carry, buf[0]))
			haveCarry = false
			i = 1
		}
		for ; i+1 < n; i += 2 {
			acc.add(sample(buf[i], buf[i+1]))
		}
		if i < n {
			carry = buf[i]
			haveCarry = true
		}
		if readErr != nil {
			if readErr != io.EOF {
				return nil, fmt.Errorf("%w: %w", ErrPCM, readErr)
			}
			break
		}
	}
	return acc.waveform(), nil
}

// sample собирает int16 из двух байтов Little Endian — так ffmpeg отдаёт s16le.
func sample(lo, hi byte) int16 { return int16(lo) | int16(hi)<<8 }

// tail — последние строки вывода ffmpeg: полный лог слишком большой.
func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 400 {
		return s
	}
	return "..." + s[len(s)-400:]
}
