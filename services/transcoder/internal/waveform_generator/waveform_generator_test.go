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

// tone — секунда синуса частотой hz и амплитудой amp: чистый тон, энергия
// которого должна уйти в одну полосу спектра.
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
	t.Run("пик и rms — по сэмплам точки, хвост — по факту", func(t *testing.T) {
		samples := repeat(8000, samplesPerPoint) // точка 1: ровный сигнал
		samples = append(samples, repeat(16000, 1)...)
		samples = append(samples, repeat(0, samplesPerPoint-1)...) // точка 2: один громкий сэмпл
		samples = append(samples, -32768, 0, 0)                    // точка 3: хвост

		w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(samples...)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		// 8000/32768·255 = 62.26 → 62, у ровного сигнала rms равен пику.
		// 16000: пик 124.5 → 125, rms 124.5/√80 = 13.9 → 14.
		// Хвост из трёх сэмплов: пик 255, rms 255/√3 = 147.2 → 147.
		want := [][2]byte{{62, 62}, {125, 14}, {255, 147}}
		if len(w.L2) != len(want)*pointSize {
			t.Fatalf("L2 = %d bytes, want %d points", len(w.L2), len(want))
		}
		for p, wr := range want {
			if peak, rms := w.L2[p*pointSize], w.L2[p*pointSize+1]; peak != wr[0] || rms != wr[1] {
				t.Errorf("point %d: peak, rms = %d, %d; want %d, %d", p, peak, rms, wr[0], wr[1])
			}
		}
		// Три точки сворачиваются в одну на уровнях выше.
		if len(w.L1) != pointSize || len(w.L0) != pointSize {
			t.Errorf("L1 = %d bytes, L0 = %d bytes; want one point on each", len(w.L1), len(w.L0))
		}
	})

	t.Run("уровни: 100, 10 и 2 точки в секунду", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			samples    int
			l2, l1, l0 int
		}{
			{"секунда", sampleRate, 100, 10, 2},
			{"несколько секунд", 3*sampleRate + 1234, 316, 32, 7},
			{"ровно точка", samplesPerPoint, 1, 1, 1},
			{"меньше точки", samplesPerPoint - 1, 1, 1, 1},
			{"пустой поток", 0, 0, 0, 0},
		} {
			t.Run(tc.name, func(t *testing.T) {
				w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(repeat(1000, tc.samples)...)))
				if err != nil {
					t.Fatalf("WaveformFromPCM() error: %v", err)
				}
				for _, level := range []struct {
					name string
					got  []byte
					want int
				}{
					{"L2", w.L2, tc.l2},
					{"L1", w.L1, tc.l1},
					{"L0", w.L0, tc.l0},
				} {
					if got := len(level.got) / pointSize; got != level.want {
						t.Errorf("%s = %d points, want %d", level.name, got, level.want)
					}
				}
			})
		}
	})

	t.Run("тишина — нули и цвет по умолчанию", func(t *testing.T) {
		w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(repeat(0, 2*samplesPerPoint)...)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		want := []byte{0, 0, silenceColor[0], silenceColor[1], silenceColor[2]}
		if !slices.Equal(w.L2, append(append([]byte{}, want...), want...)) || !slices.Equal(w.L1, want) || !slices.Equal(w.L0, want) {
			t.Errorf("silence: L2 = %v, L1 = %v, L0 = %v; want points %v", w.L2, w.L1, w.L0, want)
		}
	})

	t.Run("байты приходят по одному — непарный байт переносится", func(t *testing.T) {
		data := pcm(tone(440, 0.5)...)
		bulk, err := NewGenerator().WaveformFromPCM(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		byOne, err := NewGenerator().WaveformFromPCM(iotest.OneByteReader(bytes.NewReader(data)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		if !slices.Equal(bulk.L2, byOne.L2) {
			t.Error("one-byte reads give another L2")
		}
		if !slices.Equal(bulk.L1, byOne.L1) || !slices.Equal(bulk.L0, byOne.L0) {
			t.Error("one-byte reads give another L1 or L0")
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

func TestWaveColor(t *testing.T) {
	t.Run("цвет — базовые цвета полос, смешанные по доле их энергии с весом", func(t *testing.T) {
		a := newWaveAcc()
		for _, tc := range []struct {
			name   string
			energy [3]float64
			want   [3]uint8
		}{
			{"только Low", [3]float64{7, 0, 0}, lowBand.color},
			{"только Mid", [3]float64{0, 3, 0}, midBand.color},
			{"только High", [3]float64{0, 0, 5}, highBand.color},
			{"Low к Mid 4 к 1", [3]float64{8, 2, 0}, [3]uint8{230, 140, 67}},
			// Вес High — 8: равная энергия всех полос даёт доли 1 : 1 : 8.
			{"равная энергия — вес High решает", [3]float64{2, 2, 2}, [3]uint8{39, 209, 232}},
			{"равный вес — среднее трёх цветов", [3]float64{8, 8, 1}, [3]uint8{128, 160, 177}},
			{"масштаб энергии не важна — доли", [3]float64{0.8, 0.2, 0}, [3]uint8{230, 140, 67}},
			{"без энергии — цвет тишины", [3]float64{}, silenceColor},
		} {
			a.energy = tc.energy
			if got := a.color(); got != tc.want {
				t.Errorf("%s: color = %v, want %v", tc.name, got, tc.want)
			}
		}
	})

	t.Run("чистый тон отдаёт энергию в свою полосу", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			hz   float64
			want int
		}{
			{"низ", 60, 0},
			{"середина", 1000, 1},
			{"высоты", 3000, 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				// Первые точки — разгон фильтров с нулевого состояния.
				for p, e := range bandEnergies(tone(tc.hz, 0.5))[3:] {
					got := 0
					for b := 1; b < len(e); b++ {
						if e[b] > e[got] {
							got = b
						}
					}
					if got != tc.want {
						t.Fatalf("point %d: band energies %v, loudest is band %d; want %d", p+3, e, got, tc.want)
					}
				}
			})
		}
	})

	t.Run("пик и rms точки — сверка с наивным подсчётом", func(t *testing.T) {
		samples := tone(440, 0.5)
		w, err := NewGenerator().WaveformFromPCM(bytes.NewReader(pcm(samples...)))
		if err != nil {
			t.Fatalf("WaveformFromPCM() error: %v", err)
		}
		for p := range len(w.L2) / pointSize {
			peak, rms := pointLevel(samples[p*samplesPerPoint : (p+1)*samplesPerPoint])
			if gotP, gotR := w.L2[p*pointSize], w.L2[p*pointSize+1]; gotP != peak || gotR != rms {
				t.Fatalf("point %d: peak, rms = %d, %d; naive count gives %d, %d", p, gotP, gotR, peak, rms)
			}
		}
	})
}

// bandEnergies пропускает сэмплы через фильтры полос и возвращает энергию
// каждой полосы по точкам — сырую, без весов.
func bandEnergies(samples []int16) [][3]float64 {
	bands := [3]band{lowBand, midBand, highBand}
	var out [][3]float64
	var e [3]float64
	for i, s := range samples {
		x := float64(s) / 32768
		for b := range bands {
			y := bands[b].run(x)
			e[b] += y * y
		}
		if (i+1)%samplesPerPoint == 0 {
			out = append(out, e)
			e = [3]float64{}
		}
	}
	return out
}

// pointLevel считает пик и rms группы сэмплов в лоб — сверка с накопителем.
func pointLevel(samples []int16) (peak, rms byte) {
	maxAbs := 0
	sumSq := 0.0
	for _, s := range samples {
		if s < 0 {
			s = -s
		}
		maxAbs = max(maxAbs, int(s))
		x := float64(s) / 32768
		sumSq += x * x
	}
	return toLevel(float64(maxAbs) / 32768), toLevel(math.Sqrt(sumSq / float64(len(samples))))
}

func TestCollapse(t *testing.T) {
	t.Run("пик и rms — максимумы, цвет — от точки с максимальным пиком", func(t *testing.T) {
		// 23 точки: пик растёт, rms падает — максимум rms у первой точки
		// группы, максимум пика у последней.
		l2 := make([]byte, 0, 23*pointSize)
		for p := range 23 {
			l2 = append(l2, byte(p), byte(50-p), byte(p), 0, 0)
		}
		// Две полные группы и хвост из трёх точек.
		want := []byte{9, 50, 9, 0, 0, 19, 40, 19, 0, 0, 22, 30, 22, 0, 0}
		if got := collapse(l2, 10); !slices.Equal(got, want) {
			t.Errorf("collapse() = %v, want %v", got, want)
		}
	})

	t.Run("при равных пиках цвет берётся у первой точки", func(t *testing.T) {
		got := collapse([]byte{100, 10, 1, 2, 3, 100, 20, 4, 5, 6, 90, 30, 7, 8, 9}, 3)
		if want := []byte{100, 30, 1, 2, 3}; !slices.Equal(got, want) {
			t.Errorf("collapse() = %v, want %v", got, want)
		}
	})

	t.Run("пустой уровень даёт пустой", func(t *testing.T) {
		if got := collapse(nil, 10); len(got) != 0 {
			t.Errorf("collapse(nil) = %v, want empty", got)
		}
	})
}

// errReader — поток, который читается с ошибкой.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("pipe closed") }
