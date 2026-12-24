package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/mxbillx/audio-approve/services/transcoder/internal/audio_cutter"
	"github.com/mxbillx/audio-approve/services/transcoder/internal/waveform_generator"
)

// makeCut — нарезка из трёх файлов в рабочем каталоге: плейлист, init и сегмент.
func makeCut(t *testing.T) *audio_cutter.CutResult {
	t.Helper()
	workDir := t.TempDir()
	cut := &audio_cutter.CutResult{WorkDir: workDir, ManifestName: audio_cutter.ManifestName}
	for _, f := range []struct {
		name        string
		contentType string
		isManifest  bool
	}{
		{audio_cutter.ManifestName, audio_cutter.ContentTypeM3U8, true},
		{"init.mp4", audio_cutter.ContentTypeMP4, false},
		{"seg_000.m4s", audio_cutter.ContentTypeISOSegment, false},
	} {
		full := filepath.Join(workDir, f.name)
		content := []byte("body of " + f.name)
		if err := os.WriteFile(full, content, 0o644); err != nil {
			t.Fatalf("write %s: %v", f.name, err)
		}
		cut.Files = append(cut.Files, audio_cutter.OutputFile{
			Name:        f.name,
			FullPath:    full,
			SizeBytes:   int64(len(content)),
			ContentType: f.contentType,
			IsManifest:  f.isManifest,
		})
		cut.TotalBytes += int64(len(content))
	}
	return cut
}

// makeWave — волна из трёх уровней; тела — их имена, чтобы видеть в бакете,
// какой уровень куда лёг.
func makeWave() *waveform_generator.Waveform {
	return &waveform_generator.Waveform{L0: []byte("l0"), L1: []byte("l1-points"), L2: []byte("l2-points-and-more")}
}

// Волна уходит в хранилище вместе с нарезкой: три уровня под префиксом аудио.
func TestUpload(t *testing.T) {
	s3, c := newTestStorage(t)
	cut := makeCut(t)
	wave := makeWave()

	res, err := Upload(context.Background(), c, "audio-stream/a-1", cut, wave)
	if err != nil {
		t.Fatalf("Upload() error: %v", err)
	}

	for key, want := range map[string]string{
		"audio-stream/a-1/l0.bin":      "l0",
		"audio-stream/a-1/l1.bin":      "l1-points",
		"audio-stream/a-1/l2.bin":      "l2-points-and-more",
		"audio-stream/a-1/index.m3u8":  "body of index.m3u8",
		"audio-stream/a-1/init.mp4":    "body of init.mp4",
		"audio-stream/a-1/seg_000.m4s": "body of seg_000.m4s",
	} {
		if got := s3.object(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	const waveBytes = int64(len("l0") + len("l1-points") + len("l2-points-and-more"))
	if res.UploadedFiles != 6 || res.TotalBytes != cut.TotalBytes+waveBytes {
		t.Errorf("result = %d files, %d bytes; want 6 files, %d bytes", res.UploadedFiles, res.TotalBytes, cut.TotalBytes+waveBytes)
	}
	if res.ManifestKey != "audio-stream/a-1/index.m3u8" || res.Prefix != "audio-stream/a-1" {
		t.Errorf("result keys = %q under %q", res.ManifestKey, res.Prefix)
	}
}

// Сбой на любом файле — волна или нарезка — не оставляет в хранилище ничего.
// Сегменты заливаются параллельно: когда один падает, общий контекст группы
// отменяется, и соседний (init.mp4) может оборваться уже после того, как S3
// его принял, — он тоже должен уйти из бакета.
func TestUploadFailureCleansUp(t *testing.T) {
	for _, tc := range []struct {
		name   string
		denied string
	}{
		{"волна не залилась", "audio-stream/a-1/l2.bin"},
		{"сегмент не залился", "audio-stream/a-1/seg_000.m4s"},
		{"манифест не залился", "audio-stream/a-1/index.m3u8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s3, c := newTestStorage(t)
			s3.status[tc.denied] = 403

			if _, err := Upload(context.Background(), c, "audio-stream/a-1", makeCut(t), makeWave()); err == nil {
				t.Fatalf("Upload() error = nil, want error")
			}
			if got := s3.keys(); len(got) != 0 {
				t.Errorf("objects left after failed upload: %v", got)
			}
		})
	}
}

func TestUploadBadInput(t *testing.T) {
	_, c := newTestStorage(t)
	for _, tc := range []struct {
		name   string
		prefix string
		cut    *audio_cutter.CutResult
		wave   *waveform_generator.Waveform
	}{
		{"нет нарезки", "audio-stream/a-1", nil, makeWave()},
		{"нарезка без файлов", "audio-stream/a-1", &audio_cutter.CutResult{}, makeWave()},
		{"нет волны", "audio-stream/a-1", makeCut(t), nil},
		{"нет префикса", "", makeCut(t), makeWave()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Upload(context.Background(), c, tc.prefix, tc.cut, tc.wave); err == nil {
				t.Errorf("Upload() error = nil, want error")
			}
		})
	}
}
