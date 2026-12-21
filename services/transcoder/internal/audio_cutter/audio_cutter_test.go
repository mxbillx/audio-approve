package audio_cutter

import (
	"os/exec"
	"testing"
)

// encoderList — фрагмент вывода ffmpeg -encoders.
const encoderList = `Encoders:
 V..... libx264              libx264 H.264 / AVC / MPEG-4 AVC / AVC (codec h264)
 A....D aac                  AAC (Advanced Audio Coding)
 A....D libfdk_aac           Fraunhofer FDK AAC (codec aac)
 A....D pcm_s16le            PCM signed 16-bit little-endian
`

func TestListsEncoder(t *testing.T) {
	// Имя — второе поле: упоминание в описании не считается.
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"aac", true},
		{"libfdk_aac", true},
		{"pcm_s16le", true},
		{"libx264", true},
		{"h264", false},
		{"libmp3lame", false},
		{"Advanced", false},
	} {
		if got := listsEncoder(encoderList, tc.name); got != tc.want {
			t.Errorf("listsEncoder(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// Cutter выбирает libfdk_aac, когда он собран в ffmpeg, иначе нативный aac.
func TestNewCutterPicksEncoder(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skipf("ffmpeg is not installed: %v", err)
	}
	out, err := exec.Command("ffmpeg", "-hide_banner", "-encoders").CombinedOutput()
	if err != nil {
		t.Fatalf("ffmpeg -encoders: %v: %s", err, out)
	}

	cutter, err := NewCutter()
	if err != nil {
		t.Fatalf("NewCutter() error: %v", err)
	}
	want := EncoderNative
	if listsEncoder(string(out), EncoderFDK) {
		want = EncoderFDK
	}
	if cutter.Encoder() != want {
		t.Errorf("Encoder() = %q, want %q", cutter.Encoder(), want)
	}
}
