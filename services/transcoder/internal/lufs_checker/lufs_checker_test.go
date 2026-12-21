package lufs_checker

import (
	"errors"
	"testing"
)

// summary — итог ebur128, как его печатает ffmpeg после конца потока.
const summary = `[Parsed_ebur128_1 @ 0x7f8a1c004080] Summary:

  Integrated loudness:
    I:         -14.2 LUFS
    Threshold: -24.6 LUFS

  Loudness range:
    LRA:         6.3 LU
    Threshold: -34.7 LUFS
    LRA low:   -19.6 LUFS
    LRA high:  -13.3 LUFS
`

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		log     string
		want    float64
		wantErr bool
	}{
		{"итог из summary", "ffmpeg version 7.1\n" + summary, -14.2, false},
		{
			// До накопления гейта (первые ~400 мс) ebur128 пишет в строку
			// прогресса I: -70.0 LUFS — пол измерения, а не громкость трека.
			name: "строка прогресса до summary не считается",
			log:  "[Parsed_ebur128_1 @ 0x7f8a1c004080] t: 0.4 TARGET:-23 LUFS M:-105.7 S:-105.7 I: -70.0 LUFS LRA: 0.0 LU\n" + summary,
			want: -14.2,
		},
		{"summary не найден", "ffmpeg version 7.1\n  Stream #0:0\n", 0, true},
		{"summary без громкости", "[Parsed_ebur128_1 @ 0x7f8a1c004080] Summary:\n\n  Loudness range:\n    LRA: 6.3 LU\n", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewChecker().Parse(tt.log)
			if tt.wantErr {
				if !errors.Is(err, ErrNoSummary) {
					t.Fatalf("Parse() error = %v, want ErrNoSummary", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() error: %v", err)
			}
			if got != tt.want {
				t.Errorf("Parse() = %v, want %v", got, tt.want)
			}
		})
	}
}
