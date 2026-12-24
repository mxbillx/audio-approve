package waveform_generator

import "math"

// pointSize — байт на точку: peak, rms, r, g, b.
const pointSize = 5

// samplesPerPoint — сэмплов в одной точке Level 2: 10 мс на частоте 8 кГц.
const samplesPerPoint = 80

// Сколько точек уровня ниже сворачивается в одну точку уровня выше.
const (
	l2PerL1 = 10 // 100 точек/с → 10
	l1PerL0 = 5  // 10 точек/с → 2
)

// Waveform — волна трека на трёх уровнях детализации. Каждый уровень —
// плоский массив точек по 5 байт (peak, rms, r, g, b) без заголовка и
// разделителей: байты уходят в S3 как есть, фронт читает их в Uint8Array.
type Waveform struct {
	// L0 — обзор: 2 точки в секунду (500 мс), окно на экране — до 3 минут.
	L0 []byte
	// L1 — средний: 10 точек в секунду (100 мс), окно — до 30 секунд.
	L1 []byte
	// L2 — детальный: 100 точек в секунду (10 мс), окно — до 3 секунд.
	L2 []byte
}

// waveAcc — накопитель точек Level 2 по потоку сэмплов.
type waveAcc struct {
	// Фильтры полос: их состояние живёт от первого до последнего сэмпла.
	bands [3]band
	// Сумма квадратов выхода каждого фильтра — энергия полосы в текущей точке.
	energy [3]float64
	// Максимум |сэмпла| в текущей точке, в единицах int16.
	maxAbs int
	// Сумма квадратов сэмплов в текущей точке.
	sumSq float64
	// Сэмплов в текущей точке.
	n  int
	l2 []byte
}

func newWaveAcc() *waveAcc {
	return &waveAcc{
		bands: [3]band{lowBand, midBand, highBand},
		// 64 КБ — пять минут детального уровня: до этого append не растёт.
		l2: make([]byte, 0, 64*1024),
	}
}

// add принимает очередной сэмпл.
func (a *waveAcc) add(s int16) {
	abs := int(s)
	if abs < 0 {
		abs = -abs // модуль в int: -32768 не переполняется
	}
	a.maxAbs = max(a.maxAbs, abs)

	x := float64(s) / 32768
	a.sumSq += x * x
	for i := range a.bands {
		y := a.bands[i].run(x)
		a.energy[i] += y * y
	}

	if a.n++; a.n == samplesPerPoint {
		a.flush()
	}
}

// flush закрывает текущую точку и кладёт её в Level 2. Сэмплов может быть
// меньше samplesPerPoint только в хвосте потока — точка считается по
// фактическому их числу.
func (a *waveAcc) flush() {
	if a.n == 0 {
		return
	}
	peak := toLevel(float64(a.maxAbs) / 32768)
	// Среднеквадратичная громкость не бывает выше пика; ограничение страхует
	// от выхода за него при округлении (прямоугольный сигнал: rms == peak).
	rms := min(toLevel(math.Sqrt(a.sumSq/float64(a.n))), peak)
	color := a.color()

	a.l2 = append(a.l2, peak, rms, color[0], color[1], color[2])
	a.maxAbs, a.sumSq, a.n, a.energy = 0, 0, 0, [3]float64{}
}

// color — цвет текущей точки: базовые цвета полос, смешанные по доле энергии
// каждой полосы (с её весом) в общей энергии точки.
func (a *waveAcc) color() [3]uint8 {
	var weighted [3]float64
	total := 0.0
	for i, b := range a.bands {
		weighted[i] = a.energy[i] * b.gain
		total += weighted[i]
	}
	if total == 0 {
		return silenceColor
	}
	var mixed [3]float64
	for i, b := range a.bands {
		share := weighted[i] / total
		for ch, v := range b.color {
			mixed[ch] += share * float64(v)
		}
	}
	return [3]uint8{
		toLevel(mixed[0] / 255), toLevel(mixed[1] / 255), toLevel(mixed[2] / 255),
	}
}

// waveform закрывает хвост потока и собирает из точек Level 2 уровни L1 и L0.
func (a *waveAcc) waveform() *Waveform {
	a.flush()
	l1 := collapse(a.l2, l2PerL1)
	return &Waveform{L0: collapse(l1, l1PerL0), L1: l1, L2: a.l2}
}

// collapse сворачивает точки группами по group точек — так из Level 2 выходит
// Level 1, из Level 1 — Level 0. Пик и rms группы — максимумы по её точкам
// (rms каждой точки не выше её пика, поэтому и максимум rms не выше пика
// группы), цвет — от точки с максимальным пиком, первой из равных. Неполная
// группа в конце тоже даёт точку.
func collapse(points []byte, group int) []byte {
	out := make([]byte, 0, (len(points)/pointSize+group-1)/group*pointSize)
	for start := 0; start < len(points); start += group * pointSize {
		end := min(start+group*pointSize, len(points))
		best, rms := start, byte(0)
		for p := start; p < end; p += pointSize {
			if points[p] > points[best] {
				best = p
			}
			rms = max(rms, points[p+1])
		}
		out = append(out, points[best], rms, points[best+2], points[best+3], points[best+4])
	}
	return out
}

// toLevel переводит долю от 0 dBFS в байт: 255 = 0 dBFS.
func toLevel(v float64) byte {
	return byte(min(255, max(0, math.Round(v*255))))
}
