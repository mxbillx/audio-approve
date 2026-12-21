// Package ffmpeg_worker — один прогон ffmpeg на трек. Исходник декодируется
// один раз, а дальше звук расходится на три ветки: измерение громкости
// (lufs_checker), пики (peak_generator) и нарезку (audio_cutter). Каждая
// ветка остаётся в своём пакете и сама знает свой фильтр, выход и разбор
// результата — оркестратор только собирает их в одну команду.
package ffmpeg_worker

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_cutter"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/lufs_checker"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/peak_generator"
)

// waitDelay — сколько дать ffmpeg-у на завершение после закрытия труб:
// без предела зависший процесс держал бы воркер.
const waitDelay = 5 * time.Second

// Stage — участок общего прогона, на котором случился сбой.
type Stage int

const (
	// StageFFmpeg — сам прогон: ffmpeg упал или прерван по таймауту.
	StageFFmpeg Stage = iota + 1
	// StageLUFS — прогон прошёл, но итог громкости не разобрался.
	StageLUFS
	// StagePeaks — поток PCM для пиков оборвался.
	StagePeaks
	// StageCut — артефакты нарезки неполные.
	StageCut
)

// Error — сбой общего прогона с указанием участка.
type Error struct {
	Stage Stage
	Err   error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// Worker запускает общий прогон. Создаётся один раз на сервис.
type Worker struct {
	lufs   *lufs_checker.Checker
	peaks  *peak_generator.Generator
	cutter *audio_cutter.Cutter
}

// New собирает оркестратор из веток.
func New(lufs *lufs_checker.Checker, peaks *peak_generator.Generator, cutter *audio_cutter.Cutter) *Worker {
	return &Worker{lufs: lufs, peaks: peaks, cutter: cutter}
}

// Result — итоги одного прогона: что намерили и где нарезка. Cut чистит
// вызывающий (Cut.Cleanup) после выгрузки в S3.
type Result struct {
	LUFS  float64
	Peaks []float32
	Cut   *audio_cutter.CutResult
}

// Process одним прогоном ffmpeg измеряет громкость и пики src и нарезает
// его в HLS. durationSec — длительность из ffprobe: по ней пики делятся на
// бакеты, ffprobe здесь повторно не вызывается. Потолок времени задаёт ctx
// вызывающего. При любой ошибке возвращается *Error, файлы нарезки убираются.
func (w *Worker) Process(ctx context.Context, src string, durationSec float64) (*Result, error) {
	workDir, err := w.cutter.NewWorkDir()
	if err != nil {
		return nil, &Error{Stage: StageCut, Err: err}
	}
	res, err := w.run(ctx, src, durationSec, workDir)
	if err != nil {
		// Недоделанная нарезка в S3 не попадёт — ей тут не место.
		os.RemoveAll(workDir)
		return nil, err
	}
	return res, nil
}

// run — сам прогон и разбор его результатов.
func (w *Worker) run(ctx context.Context, src string, durationSec float64, workDir string) (*Result, error) {
	cmd := exec.CommandContext(ctx, "ffmpeg", w.args(src, workDir)...)
	// Не оставлять ffmpeg зависшим вечно, если трубы закрылись раньше процесса.
	cmd.WaitDelay = waitDelay
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, &Error{Stage: StageFFmpeg, Err: fmt.Errorf("stdout pipe: %w", err)}
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, &Error{Stage: StageFFmpeg, Err: fmt.Errorf("stderr pipe: %w", err)}
	}
	if err := cmd.Start(); err != nil {
		return nil, &Error{Stage: StageFFmpeg, Err: fmt.Errorf("start ffmpeg: %w", err)}
	}
	// Лог читается параллельно с прогоном, иначе он забивает трубу, и ffmpeg
	// блокируется на записи в неё.
	logCh := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(stderr)
		logCh <- string(data)
	}()

	// PCM читаем сразу и без пауз — по той же причине: пока трубу не читают,
	// ffmpeg стоит.
	peaks, readErr := w.peaks.PeaksFromPCM(stdout, durationSec, peak_generator.Buckets)

	// Статус выхода — единственный источник истины о сбое самого прогона.
	// Лог нужен и при успехе: из него берётся итог громкости.
	waitErr := cmd.Wait()
	logText := <-logCh
	switch {
	case waitErr != nil:
		return nil, &Error{Stage: StageFFmpeg, Err: fmt.Errorf("ffmpeg: %w: %s", waitErr, tailLog(logText))}
	case readErr != nil:
		return nil, &Error{Stage: StagePeaks, Err: readErr}
	}

	lufs, err := w.lufs.Parse(logText)
	if err != nil {
		return nil, &Error{Stage: StageLUFS, Err: err}
	}
	cut, err := w.cutter.Collect(workDir)
	if err != nil {
		return nil, &Error{Stage: StageCut, Err: err}
	}
	return &Result{LUFS: lufs, Peaks: peaks, Cut: cut}, nil
}

// args — команда общего прогона. Выходы идут по порядку: громкость — в лог,
// пики — в stdout, нарезка — в файлы.
func (w *Worker) args(src, workDir string) []string {
	args := []string{
		"-hide_banner", "-nostats", "-nostdin", "-y",
		// Один поток на воркер: два воркера не должны драться за CPU.
		"-threads", "1",
		"-i", src,
		"-filter_complex", w.filterGraph(),
		"-map", "[lufs_out]",
	}
	args = append(args, w.lufs.OutputArgs()...)
	args = append(args, "-map", "[peaks_out]")
	args = append(args, w.peaks.OutputArgs()...)
	args = append(args, "-map", "[cut]")
	return append(args, w.cutter.OutputArgs(workDir)...)
}

// filterGraph — граф общего прогона: [0:a] — первая аудиодорожка исходника,
// остальные не читаются. Измерение и пики прогоняют звук через свои фильтры,
// нарезка берёт его как есть — формат задаёт энкодер.
func (w *Worker) filterGraph() string {
	return strings.Join([]string{
		"[0:a]asplit=3[lufs_in][peaks_in][cut]",
		"[lufs_in]" + w.lufs.Filter() + "[lufs_out]",
		"[peaks_in]" + w.peaks.Filter() + "[peaks_out]",
	}, ";")
}

// tailLog — последние строки лога ffmpeg: полный лог в ошибке не нужен,
// ошибка уходит дальше в событие и в базу.
func tailLog(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > 5 {
		lines = lines[len(lines)-5:]
	}
	return strings.Join(lines, " | ")
}
