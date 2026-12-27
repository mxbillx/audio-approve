import { WaveformLevel, WaveformLevelsMap } from './waveformTypes';

/** Выбирает удобный интервал подписей (в секундах), чтобы между ними было ~75–110 px */
function getRulerStepSec(pxPerSec: number): { major: number; minor: number; showMs: boolean } {
    const minPxBetweenLabels = 80;
    const rawSec = minPxBetweenLabels / Math.max(0.1, pxPerSec);

    const steps = [0.25, 0.5, 1, 2, 5, 10, 15, 30, 60, 120, 300];
    const major = steps.find((s) => s >= rawSec) ?? 300;

    // Минорные риски между основными подписями
    let minor = major / 5;
    if (major === 0.25) minor = 0.05;
    else if (major === 0.5) minor = 0.1;
    else if (major === 1) minor = 0.2;
    else if (major === 2) minor = 0.5;
    else if (major === 15) minor = 5;
    else if (major === 30) minor = 5;
    else if (major === 60) minor = 15;
    else if (major === 120) minor = 30;
    else if (major === 300) minor = 60;

    return { major, minor, showMs: major < 1 };
}

function formatRulerTime(sec: number, showMs: boolean): string {
    const clamped = Math.max(0, sec);
    const mins = Math.floor(clamped / 60);
    const secs = Math.floor(clamped % 60);
    const mm = String(mins).padStart(2, '0');
    const ss = String(secs).padStart(2, '0');

    if (!showMs) return `${mm}:${ss}`;
    const tenths = Math.floor((clamped % 1) * 10);
    return `${mm}:${ss}.${tenths}`;
}

export interface RenderWaveformParams {
    ctx: CanvasRenderingContext2D;
    width: number;
    height: number;
    levels: WaveformLevelsMap;
    currentTime: number;
    duration: number;
    pxPerSec: number;
    playbackRate?: number;
}

function pickBestLevel(levels: WaveformLevelsMap, pxPerSec: number): WaveformLevel | undefined {
    // На десктопе 30с даёт ~25-30 px/s — для них 10 pps (level1) слишком мало,
    // поэтому уже с 18 px/s переключаемся на детальный level2 (100 pps).
    if (pxPerSec >= 18 && levels.level2) return levels.level2;
    if (pxPerSec >= 4 && levels.level1) return levels.level1;
    return levels.level0 || levels.level1 || levels.level2;
}

/** Агрегирует максимум peak, средний rms и взвешенный цвет RGB в интервале [tStart, tEnd] */
function sampleInterval(
    level: WaveformLevel,
    tStart: number,
    tEnd: number,
    out: { peak: number; rms: number; r: number; g: number; b: number }
) {
    const { data, pps } = level;
    const total = Math.floor(data.length / 5);
    if (total === 0) {
        out.peak = 0;
        out.rms = 0;
        return;
    }

    const exactStart = tStart * pps;
    const exactEnd = tEnd * pps;

    // Если зум крупный (меньше 1 точки на столбец) — плавная линейная интерполяция
    if (exactEnd - exactStart <= 1) {
        const i0 = Math.max(0, Math.min(total - 1, Math.floor(exactStart)));
        const i1 = Math.max(0, Math.min(total - 1, i0 + 1));
        const frac = Math.max(0, Math.min(1, exactStart - i0));
        const o0 = i0 * 5;
        const o1 = i1 * 5;

        out.peak = data[o0] + (data[o1] - data[o0]) * frac;
        out.rms = data[o0 + 1] + (data[o1 + 1] - data[o0 + 1]) * frac;
        out.r = Math.round(data[o0 + 2] + (data[o1 + 2] - data[o0 + 2]) * frac);
        out.g = Math.round(data[o0 + 3] + (data[o1 + 3] - data[o0 + 3]) * frac);
        out.b = Math.round(data[o0 + 4] + (data[o1 + 4] - data[o0 + 4]) * frac);
        return;
    }

    // Если в столбец попадает несколько точек — сохраняем пики, усредняем RMS и плавно смешиваем цвета
    const idxStart = Math.max(0, Math.floor(exactStart));
    const idxEnd = Math.min(total - 1, Math.ceil(exactEnd));

    let maxPeak = 0;
    let sumRms = 0;
    let sumR = 0;
    let sumG = 0;
    let sumB = 0;
    let totalWeight = 0;
    let count = 0;

    for (let i = idxStart; i <= idxEnd; i++) {
        const o = i * 5;
        const p = data[o];
        const rms = data[o + 1];

        if (p > maxPeak) maxPeak = p;
        sumRms += rms;
        count++;

        const w = Math.max(1, p);
        sumR += data[o + 2] * w;
        sumG += data[o + 3] * w;
        sumB += data[o + 4] * w;
        totalWeight += w;
    }

    out.peak = maxPeak;
    out.rms = count > 0 ? sumRms / count : 0;
    out.r = totalWeight > 0 ? Math.round(sumR / totalWeight) : 255;
    out.g = totalWeight > 0 ? Math.round(sumG / totalWeight) : 150;
    out.b = totalWeight > 0 ? Math.round(sumB / totalWeight) : 20;
}


// Компенсация задержки аудио-буфера браузера (~80 мс), чтобы удар в ушах совпадал с пересечением плейхеда
const AUDIO_LATENCY_SEC = 0.04;

function traceOneSidedEnvelope(
    ctx: CanvasRenderingContext2D,
    xs: Float32Array,
    ys: Float32Array,
    count: number,
    baselineY: number
) {
    if (count === 0) return;
    ctx.beginPath();
    ctx.moveTo(xs[0], baselineY);
    for (let i = 0; i < count; i++) {
        ctx.lineTo(xs[i], baselineY - ys[i]);
    }
    ctx.lineTo(xs[count - 1], baselineY);
    ctx.closePath();
}
function traceStackedBand(
    ctx: CanvasRenderingContext2D,
    xs: Float32Array,
    bottomYs: Float32Array,
    topYs: Float32Array,
    count: number,
    baselineY: number
) {
    if (count <= 0) return;

    ctx.beginPath();
    // Верхний контур текущего слоя
    ctx.moveTo(xs[0], baselineY - topYs[0]);
    for (let i = 1; i < count; i++) {
        ctx.lineTo(xs[i], baselineY - topYs[i]);
    }
    // Нижний контур — ровно по верхушке предыдущего слоя
    for (let i = count - 1; i >= 0; i--) {
        ctx.lineTo(xs[i], baselineY - bottomYs[i]);
    }
    ctx.closePath();
}

function formatCleanTick(sec: number, showMs?: boolean): string {
    const clamped = Math.max(0, sec);
    const mins = Math.floor(clamped / 60);
    const secs = Math.floor(clamped % 60);
    if (showMs) {
        const tenths = Math.floor((clamped % 1) * 10);
        return `${mins}:${String(secs).padStart(2, '0')}.${tenths}`;
    }
    return `${mins}:${String(secs).padStart(2, '0')}`;
}

export function renderWaveformCanvas({
    ctx,
    width,
    height,
    levels,
    currentTime,
    duration,
    pxPerSec,
}: RenderWaveformParams) {
    ctx.clearRect(0, 0, width, height);

    const rulerHeight = 24;
    const waveTop = 6;
    const baselineY = height - rulerHeight;
    const waveHeight = Math.max(48, baselineY - waveTop);
    const centerX = Math.floor(width / 2);
    const maxAmp = waveHeight - 6;

    const activeLevel = pickBestLevel(levels, pxPerSec);
    const rawShift = activeLevel ? 0.5 / activeLevel.pps + AUDIO_LATENCY_SEC : 0;
    const visualTime = currentTime <= 0.001 ? 0 : Math.max(0, currentTime - rawShift);

    // 1. Воздушная вертикальная сетка таймингов на фоне волны
    if (duration > 0 && pxPerSec > 0) {
        ctx.save();

        const { major, minor, showMs } = getRulerStepSec(pxPerSec);
        const visibleStartSec = Math.max(0, visualTime - (centerX + 30) / pxPerSec);
        const visibleEndSec = Math.min(duration, visualTime + (width - centerX + 30) / pxPerSec);
        const firstTick = Math.floor(visibleStartSec / minor) * minor;

        const bodyFont = typeof document !== 'undefined'
            ? getComputedStyle(document.body).fontFamily
            : '"Inter", system-ui, sans-serif';

        ctx.font = `600 11px ${bodyFont}`;
        if ('fontVariantNumeric' in ctx) {
            ctx.fontVariantNumeric = 'tabular-nums';
        }
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';

        const labelY = baselineY + rulerHeight * 0.52;
        const fadeZone = 32;

        for (let t = firstTick; t <= visibleEndSec + minor * 0.5; t += minor) {
            const cleanT = Math.round(t * 1000) / 1000;
            if (cleanT < 0 || cleanT > duration) continue;

            const x = centerX + (cleanT - visualTime) * pxPerSec;
            if (x < -30 || x > width + 30) continue;

            const distFromEdge = Math.min(x, width - x);
            const edgeAlpha = Math.max(0, Math.min(1, distFromEdge / fadeZone));
            if (edgeAlpha <= 0.01) continue;

            const crispX = Math.round(x) + 0.5;
            const isMajor = Math.abs(cleanT / major - Math.round(cleanT / major)) < 1e-4;

            if (isMajor) {
                ctx.strokeStyle = `rgba(99, 102, 241, ${(0.12 * edgeAlpha).toFixed(3)})`;
                ctx.lineWidth = 1;
                ctx.beginPath();
                ctx.moveTo(crispX, waveTop);
                ctx.lineTo(crispX, baselineY + 3);
                ctx.stroke();

                ctx.fillStyle = `rgba(63, 63, 70, ${(0.85 * edgeAlpha).toFixed(3)})`;
                ctx.fillText(formatCleanTick(cleanT, showMs), x, labelY);
            } else {
                ctx.fillStyle = `rgba(161, 161, 170, ${(0.5 * edgeAlpha).toFixed(3)})`;
                ctx.beginPath();
                ctx.arc(x, labelY, 1.2, 0, Math.PI * 2);
                ctx.fill();
            }
        }

        ctx.restore();
    }

    // 2. Сочная трёхслойная волна (Mid сзади, Low поверх него — чтобы басы не перекрывались)
    if (activeLevel && activeLevel.data.length >= 5 && duration > 0 && pxPerSec > 0) {
        const splitX = centerX + 0.5;
        const trackStartX = Math.max(0, splitX - visualTime * pxPerSec);
        const trackEndX = Math.min(width, splitX + (duration - visualTime) * pxPerSec);

        if (trackEndX > trackStartX) {
            ctx.save();
            ctx.beginPath();
            ctx.rect(trackStartX, waveTop, trackEndX - trackStartX, waveHeight);
            ctx.clip();

            const stepPx = 1;
            const dt = stepPx / pxPerSec;
            const viewStartT = visualTime - (centerX + 2) / pxPerSec;
            const viewEndT = visualTime + (width - centerX + 2) / pxPerSec;
            const firstBucket = Math.floor(viewStartT / dt);
            const lastBucket = Math.ceil(viewEndT / dt);
            const maxCols = Math.max(4, lastBucket - firstBucket + 2);

            const xs = new Float32Array(maxCols);
            const lowYs = new Float32Array(maxCols);
            const midYs = new Float32Array(maxCols);
            const highYs = new Float32Array(maxCols);

            let count = 0;
            const pt = { peak: 0, rms: 0, r: 0, g: 0, b: 0 };

            for (let bIdx = firstBucket; bIdx <= lastBucket; bIdx++) {
                const tStart = bIdx * dt;
                const tEnd = tStart + dt;
                const x = centerX + (tStart - visualTime) * pxPerSec;
                xs[count] = x;

                if (tEnd < 0 || tStart > duration) {
                    lowYs[count] = 0;
                    midYs[count] = 0;
                    highYs[count] = 0;
                } else {
                    sampleInterval(activeLevel, tStart, tEnd, pt);
                    const dbfsAmp = Math.min(1, pt.peak / 255) * maxAmp;

                    if (pt.peak > 0) {
                        const rawL = Math.max(0, -0.22043 * pt.r - 0.07587 * pt.g + 0.13615 * pt.b);
                        const rawM = Math.max(0, 0.09122 * pt.r + 0.05531 * pt.g - 0.08288 * pt.b);
                        const rawH = Math.max(0, 0.01918 * pt.r - 0.00955 * pt.g + 0.01132 * pt.b);

                        // Чуть поднимаем чувствительность Low и снижаем порог до 0.06,
                        // чтобы мягкий бас тоже чётко проявлялся поверх середины
                        const wL = rawL * 0.92;
                        const wM = rawM * 1.25;
                        const wH = rawH * 0.45;

                        const maxBand = Math.max(1e-4, wL, wM, wH);
                        const lowNorm = wL / maxBand;
                        const midNorm = wM / maxBand;
                        const highNorm = wH / maxBand;

                        const lClean = Math.max(0, (lowNorm - 0.06) / 0.94);
                        const mClean = Math.max(0, (midNorm - 0.04) / 0.96);
                        const hClean = Math.max(0, (highNorm - 0.04) / 0.96);

                        midYs[count] = mClean > 0 ? dbfsAmp * Math.pow(mClean, 0.65) : 0;
                        lowYs[count] = lClean > 0 ? dbfsAmp * 0.88 * Math.pow(lClean, 0.55) : 0;
                        highYs[count] = hClean > 0 ? dbfsAmp * 0.48 * Math.pow(hClean, 0.65) : 0;
                    } else {
                        lowYs[count] = 0;
                        midYs[count] = 0;
                        highYs[count] = 0;
                    }
                }
                count++;
            }

            // 1. Задний слой: Mid — сочный электрик-индиго (общий контур середины)
            traceOneSidedEnvelope(ctx, xs, midYs, count, baselineY);
            ctx.fillStyle = '#4F46E5';
            ctx.fill();

            // 2. Средний слой поверх Mid: Low — глубокий насыщенный индиго (бас всегда на виду!)
            traceOneSidedEnvelope(ctx, xs, lowYs, count, baselineY);
            ctx.fillStyle = '#312E81';
            ctx.fill();

            // 3. Передний слой у основания: High — яркий бирюзово-изумрудный акцент
            traceOneSidedEnvelope(ctx, xs, highYs, count, baselineY);
            ctx.fillStyle = '#10B981';
            ctx.fill();

            ctx.restore();
        }
    }

    // 3. Яркий акцентный плейхед с ромбом-маркером сверху
    ctx.save();
    const crispX = Math.round(centerX) + 0.5;
    const headTop = waveTop;

    ctx.strokeStyle = '#4F46E5';
    ctx.lineWidth = 1.5;
    ctx.beginPath();
    ctx.moveTo(crispX, headTop + 5);
    ctx.lineTo(crispX, baselineY + 2);
    ctx.stroke();

    ctx.fillStyle = '#4F46E5';
    ctx.beginPath();
    ctx.roundRect(crispX - 3, headTop, 6, 8, 2);
    ctx.fill();

    ctx.restore();
}
