package ffmpeg_worker

import (
	"bytes"
	"context"
	"errors"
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

// pointSize — байт на точку волны: peak, rms, r, g, b.
const pointSize = 5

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
	for _, level := range []struct {
		name     string
		got, exp []byte
	}{
		{"L0", res.Waveform.L0, wantWave.L0},
		{"L1", res.Waveform.L1, wantWave.L1},
		{"L2", res.Waveform.L2, wantWave.L2},
	} {
		if !bytes.Equal(level.got, level.exp) {
			t.Errorf("wave %s differs from the separate run: %d vs %d bytes", level.name, len(level.got), len(level.exp))
		}
	}
	// 4 секунды трека — 400 детальных точек, 40 средних и 8 обзорных.
	for _, tc := range []struct {
		name  string
		level []byte
		want  int
	}{
		{"L2", res.Waveform.L2, 400},
		{"L1", res.Waveform.L1, 40},
		{"L0", res.Waveform.L0, 8},
	} {
		if got := len(tc.level) / pointSize; got != tc.want {
			t.Errorf("%s = %d points, want %d", tc.name, got, tc.want)
		}
	}
	// Волна отражает форму трека: громкое начало, тихий хвост. При сведении
	// стерео в моно ffmpeg берёт от канала 0.707: 0.5 даёт 0.35, 0.2 — 0.14.
	// Точки Level 2 — по 10 мс, 255 = 0 dBFS.
	for _, tc := range []struct {
		name   string
		point  int
		lo, hi byte
	}{
		{"начало", 0, 84, 94},
		{"конец громкой секунды", 99, 84, 94},
		{"хвост", 399, 31, 41},
	} {
		if p := res.Waveform.L2[tc.point*pointSize]; p < tc.lo || p > tc.hi {
			t.Errorf("peak at %s (point %d) = %d, want %d..%d", tc.name, tc.point, p, tc.lo, tc.hi)
		}
	}
	// Тон чистый (440 Гц) — цвет точек один и тот же по всему треку.
	// Первая обзорная точка пропущена: в неё попадает разгон фильтров.
	first := res.Waveform.L0[pointSize+2 : 2*pointSize]
	for p := 1; p < len(res.Waveform.L0)/pointSize; p++ {
		color := res.Waveform.L0[p*pointSize+2 : (p+1)*pointSize]
		for ch := range first {
			if d := int(color[ch]) - int(first[ch]); d > 4 || d < -4 {
				t.Errorf("L0 point %d color = %v, want within 4 of %v", p, color, first)
				break
			}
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
