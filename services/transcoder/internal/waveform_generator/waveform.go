package waveform_generator

import (
	"math"
	"slices"
)

const (
	// TargetPoints — фиксированное число точек в итоговом wave.bin.
	// Покрывает широкие десктопные мониторы (2000+ px) без растягивания
	// и легко сжимается на фронте под мобильные экраны (~360 px).
	TargetPoints = 2048

	// PointSize — байт на одну точку: [peak, rms].
	PointSize = 2

	// samplesPerChunk — базовое окно накопления: 80 сэмплов = 10 мс при 8 кГц.
	samplesPerChunk = 80
)

// Waveform — готовый бинарный буфер wave.bin (4096 байт: 2048 пар [peak, rms]).
// Уходит в S3 как есть (Content-Type: application/octet-stream), фронт читает в Uint8Array.
type Waveform struct {
	Data []byte
}

type rawPoint struct {
	peak float64
	rms  float64
}

type waveAcc struct {
	maxAbs int
	sumSq  float64
	n      int
	chunks []rawPoint
}

func newWaveAcc() *waveAcc {
	return &waveAcc{
		// 30 000 чанков = 5 минут трека без реаллокаций.
		chunks: make([]rawPoint, 0, 30_000),
	}
}

func (a *waveAcc) add(s int16) {
	abs := int(s)
	if abs < 0 {
		abs = -abs
	}
	if abs > a.maxAbs {
		a.maxAbs = abs
	}

	x := float64(s) / 32768.0
	a.sumSq += x * x

	if a.n++; a.n == samplesPerChunk {
		a.flush()
	}
}

func (a *waveAcc) flush() {
	if a.n == 0 {
		return
	}
	peak := float64(a.maxAbs) / 32768.0
	rms := math.Min(math.Sqrt(a.sumSq/float64(a.n)), peak)
	a.chunks = append(a.chunks, rawPoint{peak: peak, rms: rms})
	a.maxAbs, a.sumSq, a.n = 0, 0, 0
}

// waveform сворачивает накопленные 10-мс чанки в ровно TargetPoints (2048) точек,
// нормализует по 99-му перцентилю пиков (защита от случайных кликов)
// и упаковывает в []byte для записи в wave.bin.
func (a *waveAcc) waveform() *Waveform {
	a.flush()

	total := len(a.chunks)
	out := make([]byte, TargetPoints*PointSize)
	if total == 0 {
		return &Waveform{Data: out}
	}

	// Берём 99-й перцентиль пиков в качестве опорного максимума:
	// один случайный щелчок в файле не сплющит остальную волну.
	peaks := make([]float64, total)
	for i, c := range a.chunks {
		peaks[i] = c.peak
	}
	slices.Sort(peaks)
	refIdx := min(total-1, int(float64(total)*0.99))
	refPeak := peaks[refIdx]
	if refPeak < 1e-6 {
		return &Waveform{Data: out}
	}

	for i := 0; i < TargetPoints; i++ {
		var p, r float64

		switch {
		case total == 1:
			p = a.chunks[0].peak
			r = a.chunks[0].rms
		case total >= TargetPoints:
			start := i * total / TargetPoints
			end := (i + 1) * total / TargetPoints
			if end <= start {
				end = start + 1
			}
			var sumRms float64
			for j := start; j < end; j++ {
				if a.chunks[j].peak > p {
					p = a.chunks[j].peak
				}
				sumRms += a.chunks[j].rms
			}
			r = sumRms / float64(end-start)
		default:
			pos := float64(i) * float64(total-1) / float64(TargetPoints-1)
			idx := int(pos)
			frac := pos - float64(idx)
			next := min(idx+1, total-1)
			p = a.chunks[idx].peak*(1-frac) + a.chunks[next].peak*frac
			r = a.chunks[idx].rms*(1-frac) + a.chunks[next].rms*frac
		}

		// Ограничиваем выбросы выше 99-го перцентиля до 1.0 и применяем гамму 1.4 для рельефа.
		clampedPeak := math.Min(p/refPeak, 1.0)
		clampedRms := math.Min(r/refPeak, 1.0)

		normPeak := math.Pow(clampedPeak, 1.4)
		normRms := math.Min(math.Pow(clampedRms, 1.4), normPeak)

		out[i*2] = toLevel(normPeak)
		out[i*2+1] = toLevel(normRms)
	}

	return &Waveform{Data: out}
}

func toLevel(v float64) byte {
	return byte(min(255, max(0, math.Round(v*255))))
}
