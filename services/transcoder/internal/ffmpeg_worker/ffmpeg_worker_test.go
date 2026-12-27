package ffmpeg_worker

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_cutter"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/lufs_checker"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/waveform_generator"
)

// Эти тесты идут против настоящего ffmpeg — как в образе сервиса. На машине
// без него они пропускаются, а не падают. На настоящем запускает
// `task transcoder_test`.

// requireFFmpeg пропускает тест, если ffmpeg нет в PATH.
func requireFFmpeg(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skipf("ffmpeg is not installed: %v", err)
	}
}

func newCutter(t *testing.T) *audio_cutter.Cutter {
	t.Helper()
	cutter, err := audio_cutter.NewCutter()
	if err != nil {
		t.Fatalf("NewCutter() error: %v", err)
	}
	return cutter
}

// makeSource создаёт тестовый трек: 4 секунды синуса, первая секунда
// громкая (0.5), остальные тихие (0.2) — по волне видно, что считалась
// именно ветка волны.
func makeSource(t *testing.T) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "source.wav")
	// Запятые в выражении экранированы: для фильтра они разделяют опции.
	const expr = `if(lt(t\,1)\,0.5*sin(2*PI*440*t)\,0.2*sin(2*PI*440*t))`
	out, err := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-y",
		"-f", "lavfi", "-i", "aevalsrc="+expr+":d=4:s=44100",
		"-ac", "2", "-c:a", "pcm_s16le", dst).CombinedOutput()
	if err != nil {
		t.Fatalf("make source: %v: %s", err, out)
	}
	return dst
}

// workDirs возвращает имена рабочих каталогов нарезки: по ним тест видит,
// что сбойный прогон не оставил после себя файлов.
func workDirs(t *testing.T, cutter *audio_cutter.Cutter) []string {
	t.Helper()
	// Корень рабочих каталогов знает cutter; отдельного доступа к нему нет.
	probe, err := cutter.NewWorkDir()
	if err != nil {
		t.Fatalf("NewWorkDir() error: %v", err)
	}
	root := filepath.Dir(probe)
	os.RemoveAll(probe)

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read %s: %v", root, err)
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	slices.Sort(names)
	return names
}

func fileNames(cut *audio_cutter.CutResult) []string {
	names := make([]string, 0, len(cut.Files))
	for _, f := range cut.Files {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	return names
}

// Общий прогон обязан давать ровно то, что три отдельных прогона: исходник
// тот же, декодируется он лишь один раз вместо трёх.
func TestProcessMatchesSeparateRuns(t *testing.T) {
	requireFFmpeg(t)
	src := makeSource(t)
	ctx := context.Background()
	cutter := newCutter(t)

	res, err := New(lufs_checker.NewChecker(), waveform_generator.NewGenerator(), cutter).Process(ctx, src)
	if err != nil {
		t.Fatalf("Process() error: %v", err)
	}
	defer res.Cut.Cleanup()

	wantLUFS, err := lufs_checker.NewChecker().Check(ctx, src)
	if err != nil {
		t.Fatalf("separate lufs check: %v", err)
	}
	if res.LUFS != wantLUFS {
		t.Errorf("LUFS = %v, separate run gives %v", res.LUFS, wantLUFS)
	}

	wantWave, err := waveform_generator.NewGenerator().GenerateWaveform(ctx, src)
	if err != nil {
		t.Fatalf("separate waveform: %v", err)
	}
	if !bytes.Equal(res.Waveform.Data, wantWave.Data) {
		t.Errorf("wave.bin differs from the separate run: %d vs %d bytes", len(res.Waveform.Data), len(wantWave.Data))
	}

	wantLen := waveform_generator.TargetPoints * waveform_generator.PointSize
	if len(res.Waveform.Data) != wantLen {
		t.Fatalf("wave.bin = %d bytes, want %d", len(res.Waveform.Data), wantLen)
	}

	// Волна отражает форму трека с нормализацией к максимуму:
	// первая четверть (1-я секунда, амплитуда 0.5) ≈ 255,
	// остальные три четверти (амплитуда 0.2, отношение 0.4) ≈ 0.4^1.25 * 255 ≈ 81.
	wantTail := byte(math.Round(math.Pow(0.4, 1.25) * 255))
	for _, tc := range []struct {
		name   string
		point  int
		lo, hi byte
	}{
		{"начало громкой секунды", 10, 245, 255},
		{"середина громкой секунды", waveform_generator.TargetPoints / 8, 245, 255},
		{"тихий хвост", waveform_generator.TargetPoints - 10, wantTail - 6, wantTail + 6},
	} {
		p := res.Waveform.Data[tc.point*waveform_generator.PointSize]
		if p < tc.lo || p > tc.hi {
			t.Errorf("peak at %s (point %d) = %d, want %d..%d", tc.name, tc.point, p, tc.lo, tc.hi)
		}
	}

	// Нарезка — тот же набор файлов, что даёт отдельный прогон нарезки.
	wantCut, err := cutter.Cut(ctx, src)
	if err != nil {
		t.Fatalf("separate cut: %v", err)
	}
	defer wantCut.Cleanup()
	if got, want := fileNames(res.Cut), fileNames(wantCut); !slices.Equal(got, want) {
		t.Errorf("cut files = %v, separate run gives %v", got, want)
	}
	manifestPath := filepath.Join(res.Cut.WorkDir, audio_cutter.ManifestName)
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	for _, want := range []string{"#EXTM3U", `#EXT-X-MAP:URI="init.mp4"`, "#EXT-X-ENDLIST"} {
		if !strings.Contains(string(manifest), want) {
			t.Errorf("manifest lacks %q:\n%s", want, manifest)
		}
	}
	// И нарезка именно проигрывается.
	if out, err := exec.Command("ffmpeg", "-v", "error", "-nostdin", "-i", manifestPath, "-f", "null", "-").CombinedOutput(); err != nil {
		t.Errorf("cut does not play: %v: %s", err, out)
	}
}

func TestProcessFailure(t *testing.T) {
	requireFFmpeg(t)
	src := filepath.Join(t.TempDir(), "source.bin")
	if err := os.WriteFile(src, []byte("это не аудио"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	cutter := newCutter(t)
	before := workDirs(t, cutter)

	res, err := New(lufs_checker.NewChecker(), waveform_generator.NewGenerator(), cutter).Process(context.Background(), src)

	if res != nil || err == nil {
		t.Fatalf("Process() = %v, %v; want error", res, err)
	}
	var stageErr *Error
	if !errors.As(err, &stageErr) || stageErr.Stage != StageFFmpeg {
		t.Errorf("Process() error = %v, want *Error with stage %d", err, StageFFmpeg)
	}
	// Файлы недоделанной нарезки не должны оставаться на диске.
	if after := workDirs(t, cutter); !slices.Equal(before, after) {
		t.Errorf("work dirs before %v, after %v: failed run left files behind", before, after)
	}
}
