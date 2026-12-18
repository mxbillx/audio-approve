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
	// Buckets — фиксированное число бакетов, которое возвращает GeneratePeaks.
	Buckets = 2000
	// sampleRate — частота декодирования (моно): 8 кГц достаточно для пиков.
	sampleRate = 8000
	// pipeBufSize — размер буфера чтения stdout ffmpeg'а.
	pipeBufSize = 32 * 1024
	// waitDelay — сколько дать ffmpeg'у на завершение после закрытия pipe.
	waitDelay = 5 * time.Second
)

// GeneratePeaks возвращает buckets пиков аудио: значения 0..1 относительно
// 0 dBFS, без автонормализации. durationSec — уже готовая длительность
// из ffprobe, ffprobe здесь повторно не вызывается.
func GeneratePeaks(ctx context.Context, inputPath string, durationSec float64, buckets int) ([]float32, error) {
	if inputPath == "" {
		return nil, errors.New("input path is empty")
	}
	if durationSec <= 0 || buckets <= 0 {
		return nil, fmt.Errorf("bad duration %v or buckets %d", durationSec, buckets)
	}

	peaks := make([]float32, buckets)

	totalSamples := int64(durationSec * sampleRate)
	if totalSamples < int64(buckets) {
		// Аудио короче одного сэмпла на бакет: пики не считаем, нули и так на месте.
		return peaks, nil
	}
	samplesPerBucket := totalSamples / int64(buckets)

	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-v", "error",
		"-threads", "1",
		"-i", inputPath,
		"-vn", "-ac", "1", "-ar", "8000",
		"-f", "s16le", "pipe:1",
	)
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
		n, readErr := stdout.Read(buf)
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
				err = fmt.Errorf("read pcm: %w", readErr)
				break loop
			}
			break loop
		}
	}

	// Хвост: последний неполный бакет сохраняем как есть, остальное — нули.
	if !lastBucket && inBucket > 0 {
		flush()
	}

	// Статус выхода — единственный источник истины об ошибке; stderr из
	// горутины — только диагностика. Дождаться горутину нужно в любом
	// случае: она дочитывает stderr, и без её результата Wait может
	// завершиться раньше, чем труба опустеет.
	waitErr := cmd.Wait()
	stderrText := <-stderrCh
	if err == nil && waitErr != nil {
		err = fmt.Errorf("ffmpeg failed: %w: %s", waitErr, tail(stderrText))
	}
	if err != nil {
		return nil, err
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
