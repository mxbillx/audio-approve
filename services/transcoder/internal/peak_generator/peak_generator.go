// Package peak_generator считает массив пиков (waveform peaks) аудиофайла:
// аудио декодируется ffmpeg'ом в моно PCM 8 кГц и режется на фиксированное
// число бакетов, в каждом берётся максимум амплитуды относительно 0 dBFS.
package peak_generator

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os/exec"
	"strings"
	"time"
)

const (
	// Buckets — фиксированное число бакетов, которое возвращают пики.
	Buckets = 2000
	// sampleRate — частота декодирования (моно): 8 кГц достаточно для пиков.
	sampleRate = 8000
	// pipeBufSize — размер буфера чтения stdout ffmpeg'а.
	pipeBufSize = 32 * 1024
	// waitDelay — сколько дать ffmpeg'у на завершение после закрытия pipe.
	waitDelay = 5 * time.Second
)

// ErrPCM — поток PCM из ffmpeg оборвался или не читается: пики неполные.
var ErrPCM = errors.New("read pcm from ffmpeg")

// Generator считает пики через ffmpeg. Создаётся один раз на сервис.
type Generator struct{}

// NewGenerator возвращает Generator.
func NewGenerator() *Generator { return &Generator{} }

// Filter — ветка фильтр-графа, готовящая звук для пиков: моно 8 кГц s16.
func (g *Generator) Filter() string {
	return fmt.Sprintf("aformat=sample_fmts=s16:sample_rates=%d:channel_layouts=mono", sampleRate)
}

// OutputArgs — куда ветка отдаёт звук: сырой PCM в stdout.
func (g *Generator) OutputArgs() []string { return []string{"-f", "s16le", "pipe:1"} }

// GeneratePeaks возвращает Buckets пиков аудио отдельным прогоном ffmpeg —
// когда нужны только пики. durationSec — уже готовая длительность из ffprobe,
// ffprobe здесь повторно не вызывается. Вместе с громкостью и нарезкой пики
// считает один общий прогон (см. ffmpeg_worker).
func (g *Generator) GeneratePeaks(ctx context.Context, inputPath string, durationSec float64, buckets int) ([]float32, error) {
	if inputPath == "" {
		return nil, errors.New("input path is empty")
	}
	if durationSec <= 0 || buckets <= 0 {
		return nil, fmt.Errorf("bad duration %v or buckets %d", durationSec, buckets)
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
	peaks, readErr := g.PeaksFromPCM(stdout, durationSec, buckets)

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
		return nil, fmt.Errorf("ffmpeg peaks failed: %w: %s", waitErr, tail(stderrText))
	}
	return peaks, nil
}

// PeaksFromPCM считает buckets пиков из сырого PCM — моно s16le на частоте
// sampleRate, каким звук отдаёт ветка Filter. Значения 0..1 относительно
// 0 dBFS, без автонормализации. Аудио короче одного сэмпла на бакет даёт
// нули: рассчитывать пики не из чего.
func (g *Generator) PeaksFromPCM(r io.Reader, durationSec float64, buckets int) ([]float32, error) {
	if durationSec <= 0 || buckets <= 0 {
		return nil, fmt.Errorf("bad duration %v or buckets %d", durationSec, buckets)
	}
	peaks := make([]float32, buckets)

	totalSamples := int64(durationSec * sampleRate)
	if totalSamples < int64(buckets) {
		// Поток всё равно дочитываем: иначе ffmpeg заблокируется на записи.
		_, err := io.Copy(io.Discard, r)
		return peaks, err
	}
	samplesPerBucket := totalSamples / int64(buckets)

	// Читаем сырой s16le PCM. Read может вернуть нечётное число байт —
	// непарный байт переносим на следующий вызов.
	buf := make([]byte, pipeBufSize)
	var carry byte
	var haveCarry bool

	var (
		bucketIdx  int     // текущий бакет
		inBucket   int64   // сэмплов уже положено в текущий бакет
		maxVal     int32   // максимум амплитуды в текущем бакете
		lastBucket = false // все бакеты заполнены — остаток сливаем в последний
	)

	flush := func() {
		peak := float32(maxVal) / 32768.0
		// Три знака после запятой + потолок 1.0 (математически недостижим,
		// страховка от погрешностей float).
		peak = float32(math.Round(float64(peak)*1000) / 1000)
		if peak > 1.0 {
			peak = 1.0
		}
		if lastBucket {
			// Погрешность длительности VBR MP3: сэмплов больше, чем
			// totalSamples — остаток max'ом в последний бакет.
			if peak > peaks[buckets-1] {
				peaks[buckets-1] = peak
			}
			return
		}
		peaks[bucketIdx] = peak
	}

loop:
	for {
		n, readErr := r.Read(buf)
		for i := range n {
			if haveCarry {
				// Старший байт int16 (Little Endian) пришёл.
				v := int32(int16(binary.LittleEndian.Uint16([]byte{carry, buf[i]})))
				if v < 0 {
					v = -v // модуль в int32: -32768 не переполняется
				}
				if v > maxVal {
					maxVal = v
				}
				haveCarry = false

				inBucket++
				if inBucket == samplesPerBucket {
					flush()
					if bucketIdx == buckets-1 {
						lastBucket = true
					} else {
						bucketIdx++
					}
					inBucket = 0
					maxVal = 0
				}
				continue
			}
			carry = buf[i]
			haveCarry = true
		}
		if readErr != nil {
			if readErr != io.EOF {
				return nil, fmt.Errorf("%w: %w", ErrPCM, readErr)
			}
			break loop
		}
	}

	// Хвост: неполный бакет сохраняем как есть — в последнем он сливается
	// максимумом с уже посчитанным, — остальные остаются нулями.
	if inBucket > 0 {
		flush()
	}
	return peaks, nil
}

// tail — последние строки вывода ffmpeg: полный лог слишком большой.
func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 400 {
		return s
	}
	return "..." + s[len(s)-400:]
}
