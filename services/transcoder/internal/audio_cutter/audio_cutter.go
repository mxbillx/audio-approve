// Package audio_cutter нарезает проверенный аудиофайл в fMP4 HLS во
// временную директорию.
// Выгрузку результатов в S3 выполняет вызывающий код: он же удаляет
// CutResult.WorkDir после успешной выгрузки.
package audio_cutter

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// ManifestName — имя плейлиста в WorkDir.
	ManifestName = "index.m3u8"
	// InitName — имя fMP4 init-сегмента.
	InitName = "init.mp4"
	// segmentPattern — шаблон имён медиа-сегментов ffmpeg.
	segmentPattern = "seg_%03d.m4s"

	// cutTimeout — жёсткий потолок на отдельный прогон ffmpeg (Cut). В общем
	// прогоне ffmpeg_worker нарезка идёт под его потолком — нарезка должна
	// укладываться в свой с запасом, иначе причина обрыва неясна.
	cutTimeout = 2 * time.Minute

	// tmpRoot — корень временных рабочих каталогов.
	tmpRoot = "/tmp/hls"

	// EncoderFDK — быстрый AAC-энкодер libfdk-aac. Есть только в сборках
	// с ним: образ transcoder собирает ffmpeg сам, в apk его нет.
	EncoderFDK = "libfdk_aac"
	// EncoderNative — нативный энкодер ffmpeg: медленнее, зато есть всегда.
	EncoderNative = "aac"
)

// ContentType — готовые MIME-типы для выгрузки в S3.
const (
	ContentTypeM3U8       = "application/vnd.apple.mpegurl"
	ContentTypeMP4        = "audio/mp4"
	ContentTypeISOSegment = "video/iso.segment"
)

// OutputFile — один файл нарезки, готовый к выгрузке в S3.
type OutputFile struct {
	// Name — относительное имя внутри WorkDir.
	Name string
	// FullPath — полный путь на диске.
	FullPath string
	// SizeBytes — размер файла в байтах.
	SizeBytes int64
	// ContentType — MIME-тип для S3.
	ContentType string
	// IsManifest — true только для index.m3u8.
	IsManifest bool
}

// CutResult — результат нарезки. WorkDir вызывающий удаляет сам
// (Cleanup) после выгрузки всех Files в S3.
type CutResult struct {
	// WorkDir — временная папка с результатами.
	WorkDir string
	// ManifestName — имя плейлиста ("index.m3u8").
	ManifestName string
	// Files — все файлы (плейлист, init, сегменты).
	Files []OutputFile
	// TotalBytes — суммарный вес всех файлов.
	TotalBytes int64
	// SegmentCount — количество .m4s сегментов.
	SegmentCount int
}

// Cleanup удаляет временную папку с результатами нарезки.
func (r *CutResult) Cleanup() {
	if r != nil && r.WorkDir != "" {
		os.RemoveAll(r.WorkDir)
	}
}

// CleanupStale удаляет рабочие каталоги, оставшиеся от предыдущих запусков:
// воркер мог упасть до выгрузки, и /tmp/hls/<uuid>/ остаётся на диске.
// Вызывается при старте пула воркеров; каталоги старше maxAge считаются
// мёртвыми — задачи в очереди живут не дольше MaxAge стрима.
func CleanupStale(maxAge time.Duration) {
	entries, err := os.ReadDir(tmpRoot)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("cleanup %s: %v", tmpRoot, err)
		}
		return
	}
	cutoff := time.Now().Add(-maxAge)
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !e.IsDir() || info.ModTime().After(cutoff) {
			continue
		}
		dir := filepath.Join(tmpRoot, e.Name())
		if err := os.RemoveAll(dir); err != nil {
			log.Printf("cleanup %s: %v", dir, err)
			continue
		}
		log.Printf("cleanup: removed stale %s", dir)
	}
}

// Cutter нарезает аудио через ffmpeg. Создаётся один раз на сервис.
type Cutter struct {
	// encoder — AAC-энкодер нарезки.
	encoder string
}

// NewCutter создаёт Cutter и выбирает энкодер по возможностям ffmpeg:
// libfdk_aac, если он собран, иначе нативный aac.
func NewCutter() (*Cutter, error) {
	encoder := EncoderNative
	ok, err := hasEncoder(EncoderFDK)
	if err != nil {
		return nil, err
	}
	if ok {
		encoder = EncoderFDK
	}
	log.Printf("audio cutter: aac encoder %s", encoder)
	return &Cutter{encoder: encoder}, nil
}

// hasEncoder сообщает, собран ли энкодер name в ffmpeg.
func hasEncoder(name string) (bool, error) {
	out, err := exec.Command("ffmpeg", "-hide_banner", "-encoders").Output()
	if err != nil {
		return false, fmt.Errorf("ffmpeg -encoders: %w", err)
	}
	return listsEncoder(string(out), name), nil
}

// listsEncoder ищет энкодер в выводе ffmpeg -encoders: строка списка —
// " A....D libfdk_aac  FDK-AAC (AAC) [...]", имя — второе поле.
func listsEncoder(out, name string) bool {
	for line := range strings.SplitSeq(out, "\n") {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[1] == name {
			return true
		}
	}
	return false
}

// Encoder — какой AAC-энкодер выбрал NewCutter.
func (c *Cutter) Encoder() string { return c.encoder }

// Cut нарезает src в /tmp/hls/<uuid>/ отдельным прогоном ffmpeg — когда
// нужна только нарезка. Вместе с громкостью и волной её делает один общий
// прогон (см. ffmpeg_worker). При любой ошибке (ffmpeg, сканирование, пустые
// артефакты) workDir удаляется перед возвратом ошибки.
func (c *Cutter) Cut(ctx context.Context, src string) (*CutResult, error) {
	if src == "" {
		return nil, errors.New("audio source is empty")
	}
	workDir, err := c.NewWorkDir()
	if err != nil {
		return nil, err
	}
	if err := c.runFFmpeg(ctx, src, workDir); err != nil {
		os.RemoveAll(workDir)
		return nil, err
	}
	res, err := c.Collect(workDir)
	if err != nil {
		os.RemoveAll(workDir)
		return nil, err
	}
	return res, nil
}

// NewWorkDir создаёт каталог под нарезку. Удаляет его владелец результата —
// CutResult.Cleanup после выгрузки в S3.
func (c *Cutter) NewWorkDir() (string, error) {
	workDir := filepath.Join(tmpRoot, uuid.NewString())
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return "", fmt.Errorf("create work dir: %w", err)
	}
	return workDir, nil
}

// OutputArgs — чем и куда кодируется звук ветки нарезки: AAC 320k/48kHz/
// stereo в HLS fMP4 VOD, сегменты по 6 секунд, файлы в workDir.
func (c *Cutter) OutputArgs(workDir string) []string {
	return []string{
		// Один поток на воркер: два воркера не должны драться за CPU.
		"-threads", "1",
		"-c:a", c.encoder,
		"-b:a", "320k",
		"-ar", "48000",
		"-ac", "2",
		"-f", "hls",
		"-hls_time", "6",
		"-hls_playlist_type", "vod",
		"-hls_segment_type", "fmp4",
		"-hls_fmp4_init_filename", InitName,
		"-hls_segment_filename", filepath.Join(workDir, segmentPattern),
		filepath.Join(workDir, ManifestName),
	}
}

// runFFmpeg — нарезка отдельным прогоном: исходник уходит в энкодер как есть,
// ffmpeg сам приводит его к формату энкодера. -vn отбрасывает вшитую обложку
// (attached_pic), без неё ffmpeg падает на fMP4-сегментах.
func (c *Cutter) runFFmpeg(ctx context.Context, src, workDir string) error {
	ctx, cancel := context.WithTimeout(ctx, cutTimeout)
	defer cancel()

	args := append([]string{"-y", "-i", src, "-vn"}, c.OutputArgs(workDir)...)
	if out, err := exec.CommandContext(ctx, "ffmpeg", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("ffmpeg cut failed: %w: %s", err, tail(string(out)))
	}
	return nil
}

// Collect сканирует workDir, собирает Files и проверяет обязательные
// артефакты: index.m3u8, init.mp4 и хотя бы один непустой .m4s.
func (c *Cutter) Collect(workDir string) (*CutResult, error) {
	entries, err := os.ReadDir(workDir)
	if err != nil {
		return nil, fmt.Errorf("read work dir: %w", err)
	}

	res := &CutResult{WorkDir: workDir, ManifestName: ManifestName}
	var haveInit, haveManifest bool
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		info, err := e.Info()
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", name, err)
		}
		size := info.Size()
		if size == 0 {
			return nil, fmt.Errorf("output file %s is empty", name)
		}

		of := OutputFile{
			Name:      name,
			FullPath:  filepath.Join(workDir, name),
			SizeBytes: size,
		}
		switch {
		case name == ManifestName:
			of.ContentType = ContentTypeM3U8
			of.IsManifest = true
			haveManifest = true
		case name == InitName:
			of.ContentType = ContentTypeMP4
			haveInit = true
		case strings.HasSuffix(name, ".m4s"):
			of.ContentType = ContentTypeISOSegment
			res.SegmentCount++
		default:
			// Чужих файлов ffmpeg тут не создаёт; на всякий случай — не
			// включаем в результат, чтобы в S3 не ушёл мусор.
			continue
		}

		res.Files = append(res.Files, of)
		res.TotalBytes += size
	}

	switch {
	case len(res.Files) == 0:
		return nil, errors.New("ffmpeg produced no output files")
	case !haveManifest:
		return nil, errors.New("index.m3u8 is missing")
	case !haveInit:
		return nil, errors.New("init.mp4 is missing")
	case res.SegmentCount == 0:
		return nil, errors.New("no .m4s segments produced")
	}
	return res, nil
}

// tail — последние строки stderr ffmpeg: полный лог слишком большой.
func tail(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > 5 {
		lines = lines[len(lines)-5:]
	}
	return strings.Join(lines, " | ")
}
