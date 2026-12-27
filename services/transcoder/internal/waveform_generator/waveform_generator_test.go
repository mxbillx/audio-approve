package waveform_generator

import (
	"bytes"
	"context"
	"errors"
	"math"
	"slices"
	"testing"
	"testing/iotest"
)

// pcm собирает сырой поток s16le из сэмплов — каким его отдаёт ffmpeg.
func pcm(samples ...int16) []byte {
	data := make([]byte, 2*len(samples))
	for i, s := range samples {
		data[2*i], data[2*i+1] = byte(s), byte(s>>8) // little endian
	}
	return data
}

// tone — секунда синуса частотой hz и амплитудой amp.
func tone(hz, amp float64) []int16 {
	samples := make([]int16, sampleRate)
	for i := range samples {
		samples[i] = int16(math.Round(amp * 32767 * math.Sin(2*math.Pi*hz*float64(i)/sampleRate)))
	}
	return samples
}

// repeat — n копий сэмпла: ровный сигнал, у него rms равен пику.
func repeat(s int16, n int) []int16 {
	samples := make([]int16, n)
	for i := range samples {
		samples[i] = s
	}
	return samples
}

func TestWaveformFromPCM(t *testing.T) {
	t.Run("всегда возвращает ровно TargetPoints точек (peak, rms)", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			samples int
		}{
			{"пустой поток", 0},
			{"меньше одного чанка", samplesPerChunk - 1},
			{"короткий трек (< 10 сек, интерполяция)", 2 * sampleRate},
			{"длинный трек (> 20 сек, сжатие)", 30*sampleRate + 123},
		} {
			t.Run(tc.name, func(t *testing.T) {
				w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(repeat(4000, tc.samples)...)))
				if err != nil {
					t.Fatalf("WaveformFromPCM() error: %v", err)
				}
				wantLen := TargetPoints * PointSize
				if len(w.Data) != wantLen {
					t.Fatalf("len(Data) = %d bytes, want %d", len(w.Data), wantLen)
				}
			})
		}
	})

	t.Run("ровный сигнал нормализуется в 255 и rms равен пику", func(t *testing.T) {
		// Даже тихий ровный сигнал (1000 из 32768) после нормализации заполняет высоту (255).
		samples := repeat(1000, TargetPoints*samplesPerChunk)
		w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(samples...)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		for i := range TargetPoints {
			peak := w.Data[i*PointSize]
			rms := w.Data[i*PointSize+1]
			if peak != 255 || rms != 255 {
				t.Fatalf("point %d: peak, rms = %d, %d; want 255, 255", i, peak, rms)
			}
		}
	})

	t.Run("контраст пиков и условие rms <= peak", func(t *testing.T) {
		// Ровно TargetPoints чанков (1 к 1 без сжатия):
		// первая половина — уровень 16000 (0.5 от макс), вторая — 32000 (1.0 от макс),
		// плюс один импульсный чанк с одним громким сэмплом.
		half := TargetPoints / 2
		samples := repeat(16000, (half-1)*samplesPerChunk)
		samples = append(samples, 32000)
		samples = append(samples, repeat(0, samplesPerChunk-1)...) // импульсный чанк
		samples = append(samples, repeat(32000, half*samplesPerChunk)...)

		w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(samples...)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}

		// Первая точка: 0.5^1.25 * 255 ≈ 107.
		wantHalf := byte(math.Round(math.Pow(0.5, 1.25) * 255))
		if gotP, gotR := w.Data[0], w.Data[1]; gotP != wantHalf || gotR != wantHalf {
			t.Errorf("first point: peak, rms = %d, %d; want %d, %d", gotP, gotR, wantHalf, wantHalf)
		}

		// Импульсный чанк перед серединой: пик максимальный (255), а RMS сильно ниже пика.
		impIdx := (half - 1) * PointSize
		if gotP, gotR := w.Data[impIdx], w.Data[impIdx+1]; gotP != 255 || gotR >= 50 {
			t.Errorf("impulse point: peak, rms = %d, %d; want peak=255, low rms", gotP, gotR)
		}

		// Во всём треке RMS никогда не превышает Peak.
		for i := range TargetPoints {
			if p, r := w.Data[i*PointSize], w.Data[i*PointSize+1]; r > p {
				t.Fatalf("point %d: rms (%d) > peak (%d)", i, r, p)
			}
		}
	})

	t.Run("тишина даёт массив нулей", func(t *testing.T) {
		w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(repeat(0, 5*sampleRate)...)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		want := make([]byte, TargetPoints*PointSize)
		if !slices.Equal(w.Data, want) {
			t.Error("silence waveform contains non-zero bytes")
		}
	})

	t.Run("байты приходят по одному — непарный байт переносится", func(t *testing.T) {
		data := pcm(tone(440, 0.8)...)
		bulk, err := NewGenerator().WaveformFromPCM(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		byOne, err := NewGenerator().WaveformFromPCM(iotest.OneByteReader(bytes.NewReader(data)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		if !slices.Equal(bulk.Data, byOne.Data) {
			t.Error("one-byte reads produced different wave.bin data")
		}
	})

	t.Run("сбой чтения", func(t *testing.T) {
		_, err := NewGenerator().WaveformFromPCM(errReader{})
		if !errors.Is(err, ErrPCM) {
			t.Errorf("WaveformFromPCM() error = %v, want ErrPCM", err)
		}
	})

	t.Run("отдельный прогон без исходника", func(t *testing.T) {
		if _, err := NewGenerator().GenerateWaveform(context.Background(), ""); err == nil {
			t.Error("GenerateWaveform() with empty path: error = nil, want error")
		}
	})
}

// errReader — поток, который читается с ошибкой.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("pipe closed") }
