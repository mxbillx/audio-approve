// Package waveform_generator считает волну (waveform) аудиофайла: аудио
// декодируется ffmpeg'ом в моно PCM 8 кГц и режется на базовые окна по 10 мс,
// после чего сворачивается в фиксированный массив из 1024 точек (peak, rms)
// для сохранения в wave.bin.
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
	// sampleRate — частота декодирования (моно): 8 кГц достаточно для огибающей волны.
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

// GenerateWaveform возвращает волну аудио отдельным прогоном ffmpeg.
func (g *Generator) GenerateWaveform(ctx context.Context, inputPath string) (*Waveform, error) {
	if inputPath == "" {
		return nil, errors.New("input path is empty")
	}

	args := append([]string{
		"-v", "error",
		"-threads", "1",
		"-i", inputPath,
		"-af", g.Filter(),
	}, g.OutputArgs()...)
	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	cmd.WaitDelay = waitDelay

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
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

	wave, readErr := g.WaveformFromPCM(stdout)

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

// WaveformFromPCM считает волну из сырого PCM (моно s16le на частоте sampleRate).
func (g *Generator) WaveformFromPCM(r io.Reader) (*Waveform, error) {
	acc := newWaveAcc()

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

func sample(lo, hi byte) int16 { return int16(lo) | int16(hi)<<8 }

func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) <= 400 {
		return s
	}
	return "..." + s[len(s)-400:]
}
