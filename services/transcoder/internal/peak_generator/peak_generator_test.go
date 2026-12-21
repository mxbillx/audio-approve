package peak_generator

import (
	"bytes"
	"errors"
	"math"
	"testing"
	"testing/iotest"
)

// Параметры потока в тестах: 4 бакета на 16 сэмплов (2 мс на частоте 8 кГц),
// то есть по 4 сэмпла на бакет.
const (
	testBuckets  = 4
	testDuration = float64(16) / sampleRate
)

// pcm собирает сырой поток s16le из сэмплов — каким его отдаёт ffmpeg.
func pcm(samples ...int16) []byte {
	data := make([]byte, 2*len(samples))
	for i, s := range samples {
		data[2*i], data[2*i+1] = byte(s), byte(s>>8) // little endian
	}
	return data
}

func TestPeaksFromPCM(t *testing.T) {
	// Четыре полных бакета: в каждом максимум амплитуды, знак не важен.
	full := pcm(1000, -2000, 300, 0, 5000, 0, 0, 0, -32768, 1, 1, 1, 0, 0, 0, 8000)
	tests := []struct {
		name string
		data []byte
		want []float32
	}{
		{"максимум амплитуды в каждом бакете", full, []float32{0.061, 0.153, 1.0, 0.244}},
		{
			// Погрешность длительности VBR MP3: сэмплов больше, чем обещала
			// длительность, — остаток максимумом уходит в последний бакет.
			name: "лишние сэмплы сливаются в последний бакет",
			data: append(append([]byte{}, full...), pcm(12000, 10)...),
			want: []float32{0.061, 0.153, 1.0, 0.366},
		},
		{
			name: "неполный бакет сохраняется, дальше нули",
			data: pcm(1000, -2000, 300, 0, 5000, 0, 0, 0, -32768, 1),
			want: []float32{0.061, 0.153, 1.0, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewGenerator().PeaksFromPCM(bytes.NewReader(tt.data), testDuration, testBuckets)
			if err != nil {
				t.Fatalf("PeaksFromPCM() error: %v", err)
			}
			assertPeaks(t, got, tt.want)
		})
	}

	t.Run("байты приходят по одному — непарный байт переносится", func(t *testing.T) {
		got, err := NewGenerator().PeaksFromPCM(iotest.OneByteReader(bytes.NewReader(full)), testDuration, testBuckets)
		if err != nil {
			t.Fatalf("PeaksFromPCM() error: %v", err)
		}
		assertPeaks(t, got, []float32{0.061, 0.153, 1.0, 0.244})
	})

	t.Run("короче сэмпла на бакет — нули, но поток дочитан", func(t *testing.T) {
		// ffmpeg блокируется на записи, пока трубу не читают: даже когда
		// считать нечего, поток нельзя бросить на середине.
		src := bytes.NewReader(pcm(1000, -2000, 300))
		got, err := NewGenerator().PeaksFromPCM(src, 0.0001, testBuckets)
		if err != nil {
			t.Fatalf("PeaksFromPCM() error: %v", err)
		}
		assertPeaks(t, got, []float32{0, 0, 0, 0})
		if src.Len() != 0 {
			t.Errorf("stream not drained: %d bytes left", src.Len())
		}
	})

	t.Run("сбой чтения", func(t *testing.T) {
		_, err := NewGenerator().PeaksFromPCM(errReader{}, testDuration, testBuckets)
		if !errors.Is(err, ErrPCM) {
			t.Errorf("PeaksFromPCM() error = %v, want ErrPCM", err)
		}
	})

	t.Run("плохие параметры", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			duration float64
			buckets  int
		}{
			{"нулевая длительность", 0, testBuckets},
			{"нет бакетов", testDuration, 0},
		} {
			if _, err := NewGenerator().PeaksFromPCM(bytes.NewReader(nil), tc.duration, tc.buckets); err == nil {
				t.Errorf("%s: PeaksFromPCM() error = nil, want error", tc.name)
			}
		}
	})
}

// errReader — поток, который читается с ошибкой.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("pipe closed") }

// assertPeaks сверяет пики с точностью до шестого знака: значения округлены
// до тысячных, сравнивать их битовое представление в float32 нет смысла.
func assertPeaks(t *testing.T, got, want []float32) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len(peaks) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > 1e-6 {
			t.Fatalf("peaks = %v, want %v (bucket %d)", got, want, i)
		}
	}
}
