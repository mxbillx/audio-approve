package waveform_generator

import "math"

// Полосы спектра: границы, вес в цвете и сам цвет. Границы Low и Mid —
// частоты, где каскад полосы отстаёт от своего центра на 3 дБ. High —
// высокочастотный срез: всё, что выше 1600 Гц, включая тарелки и транзиенты
// вплоть до Найквиста потока (4 кГц).
//
// Вес полосы — во сколько раз её энергия тяжелее при смешивании цвета. У музыки
// верха в среднем на 16 дБ тише баса (замер на реальных треках): при равных
// весах High не доминирует ни в одной точке, и голубого в волне нет вообще.
// 8 у High (+18 дБ) подобрано на глаз: бас оранжевый, середина янтарная,
// транзиенты читаются голубым.
var (
	lowBand  = newBand(20, 250, 1, [3]uint8{255, 150, 20})    // золотисто-оранжевый
	midBand  = newBand(250, 1600, 1, [3]uint8{130, 100, 255}) // яркий фиолетово-индиго
	highBand = newHighBand(1600, 8, [3]uint8{0, 230, 255})    // яркий ледяной циан
)

// silenceColor — цвет точки без энергии: тишине нечего взвешивать, а точка
// в файле обязана иметь какой-то цвет. Взят цвет Mid.
var silenceColor = midBand.color

// band — полоса спектра: фильтр (каскад звеньев), вес её энергии и цвет.
type band struct {
	// Каскад из двух звеньев: у полосы это два одинаковых полосовых звена
	// (фильтр 4-го порядка — склоны вдвое круче, 12 дБ/окт, и полосы меньше
	// перетекают друг в друга), у среза — два разных звена Баттерворта.
	stages [2]biquad
	gain   float64
	color  [3]uint8
}

// biquad — звено второго порядка (transposed direct form II).
type biquad struct {
	// Коэффициенты, нормированы на a0.
	b0, b1, b2, a1, a2 float64
	// Состояние звена.
	z1, z2 float64
}

// Добротности звеньев highpass-каскада Баттерворта 4-го порядка: пара звеньев
// с этими Q даёт на частоте среза ровно −3 дБ и спад 24 дБ/окт.
const (
	butterQ1 = 0.541196100146197
	butterQ2 = 1.3065629648763766
)

// newBand собирает полосовой фильтр потока sampleRate из двух одинаковых
// звеньев: from и to — частоты, на которых каскад отстаёт от центра полосы
// на 3 дБ.
func newBand(from, to float64, gain float64, color [3]uint8) band {
	// Расчёт ведётся в «загнутых» частотах tan(π·f/sampleRate): аналоговая
	// формула (центр — среднее геометрическое границ) у Найквиста врёт.
	lo := math.Tan(math.Pi * from / sampleRate)
	hi := math.Tan(math.Pi * to / sampleRate)
	w0 := 2 * math.Atan(math.Sqrt(lo*hi)) // центр: from и to симметричны относительно него
	// В этих частотах у звена |H|² = 1 / (1 + Q²(Ω − 1/Ω)²), где Ω — частота
	// относительно центра полосы; на границах Ω равно edge и 1/edge.
	edge := math.Sqrt(hi / lo)
	// У одного звена на границе полосы Q·(Ω − 1/Ω) = 1, у каскада из двух
	// таких — √(√2 − 1). Звенья берутся шире, чтобы каскад спадал на 3 дБ
	// ровно на from и to: звенья прежней ширины сузили бы полосу и оставили
	// между соседними провалы.
	q := math.Sqrt(math.Sqrt2-1) * edge / (edge*edge - 1)
	return band{
		stages: [2]biquad{bandSection(w0, q), bandSection(w0, q)},
		gain:   gain,
		color:  color,
	}
}

// bandSection — звено полосового фильтра с единичным (0 дБ) усилением в центре
// полосы — RBJ, Audio EQ Cookbook: у всех трёх полос одинаковый масштаб,
// их энергии сравнимы.
func bandSection(w0, q float64) biquad {
	alpha := math.Sin(w0) / (2 * q)
	a0 := 1 + alpha
	return biquad{
		b0: alpha / a0, b2: -alpha / a0,
		a1: -2 * math.Cos(w0) / a0, a2: (1 - alpha) / a0,
	}
}

// newHighBand собирает highpass-каскад Баттерворта 4-го порядка: частота
// среза cutoff, два звена с добротностями butterQ1 и butterQ2. Верхнего
// среза нет — спектр и так ограничен Найквистом потока.
func newHighBand(cutoff, gain float64, color [3]uint8) band {
	// RBJ, Audio EQ Cookbook: highpass, f0 = cutoff.
	w0 := 2 * math.Pi * cutoff / sampleRate
	cosW0 := math.Cos(w0)
	section := func(q float64) biquad {
		alpha := math.Sin(w0) / (2 * q)
		a0 := 1 + alpha
		return biquad{
			b0: (1 + cosW0) / 2 / a0, b1: -(1 + cosW0) / a0, b2: (1 + cosW0) / 2 / a0,
			a1: -2 * cosW0 / a0, a2: (1 - alpha) / a0,
		}
	}
	return band{
		stages: [2]biquad{section(butterQ1), section(butterQ2)},
		gain:   gain,
		color:  color,
	}
}

// run пропускает сэмпл через каскад и возвращает выход. Состояние звеньев
// живёт в band и не сбрасывается между точками: фильтр идёт непрерывно по
// всему файлу, иначе на границах каждых 10 мс щелчки завышали бы энергию
// полосы High.
func (b *band) run(x float64) float64 {
	return b.stages[1].run(b.stages[0].run(x))
}

// run пропускает сэмпл через звено и возвращает выход.
func (q *biquad) run(x float64) float64 {
	y := q.b0*x + q.z1
	q.z1 = q.b1*x - q.a1*y + q.z2
	q.z2 = q.b2*x - q.a2*y
	return y
}
