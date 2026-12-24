import { WaveformLevel, WaveformLevelsMap } from './waveformTypes';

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
    if (pxPerSec >= 55 && levels.level2) return levels.level2;
    if (pxPerSec >= 6 && levels.level1) return levels.level1;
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


function traceSymmetricEnvelope(
    ctx: CanvasRenderingContext2D,
    xs: Float32Array,
    ys: Float32Array,
    count: number,
    centerY: number
) {
    if (count === 0) return;
    ctx.beginPath();
    ctx.moveTo(xs[0], centerY - ys[0]);
    for (let i = 1; i < count; i++) {
        ctx.lineTo(xs[i], centerY - ys[i]);
    }
    for (let i = count - 1; i >= 0; i--) {
        ctx.lineTo(xs[i], centerY + ys[i]);
    }
    ctx.closePath();
}

// Компенсация задержки аудио-буфера браузера (~80 мс), чтобы удар в ушах совпадал с пересечением плейхеда
const AUDIO_LATENCY_SEC = 0.04;

export function renderWaveformCanvas({
    ctx,
    width,
    height,
    levels,
    currentTime,
    duration,
    pxPerSec,
    playbackRate,
}: RenderWaveformParams) {
    ctx.clearRect(0, 0, width, height);

    const centerX = Math.floor(width / 2);
    const centerY = Math.floor(height / 2);
    const maxAmp = centerY - 8;

    // 1. Тонкая горизонтальная ось тишины (0 dB)
    ctx.fillStyle = 'rgba(17, 24, 39, 0.08)';
    ctx.fillRect(0, centerY, width, 1);

    const activeLevel = pickBestLevel(levels, pxPerSec);
    if (activeLevel && activeLevel.data.length >= 5 && duration > 0) {
        const rate = playbackRate ?? 1;
        const rawShift = 0.5 / activeLevel.pps + AUDIO_LATENCY_SEC * rate;
        const visualTime = currentTime <= 0.001 ? 0 : Math.max(0, currentTime - rawShift);

        // Жёсткие пиксельные границы начала (00:00) и конца (duration) трека на экране
        const splitX = centerX + 0.5;
        const trackStartX = Math.max(0, splitX - visualTime * pxPerSec);
        const trackEndX = Math.min(width, splitX + (duration - visualTime) * pxPerSec);

        if (trackEndX > trackStartX) {
            ctx.save();
            ctx.beginPath();
            ctx.rect(trackStartX, 0, trackEndX - trackStartX, height);
            ctx.clip();

            const step = 1;
            const worldOffsetPx = (visualTime * pxPerSec) % step;
            const maxCols = Math.ceil(width / step) + 3;

            const xs = new Float32Array(maxCols);
            const peakYs = new Float32Array(maxCols);
            const rmsYs = new Float32Array(maxCols);
            const colors: string[] = [];

            let count = 0;
            const pt = { peak: 0, rms: 0, r: 255, g: 150, b: 20 };

            for (let x = -worldOffsetPx; x <= width + step; x += step) {
                const tStart = visualTime + (x - centerX) / pxPerSec;
                const tEnd = visualTime + (x + step - centerX) / pxPerSec;
                xs[count] = x;

                if (tEnd < 0 || tStart > duration) {
                    peakYs[count] = 0;
                    rmsYs[count] = 0;
                    colors.push('rgb(120, 128, 140)');
                } else {
                    sampleInterval(activeLevel, tStart, tEnd, pt);
                    peakYs[count] = pt.peak > 0 ? Math.max(1, (pt.peak / 255) * maxAmp) : 0;
                    rmsYs[count] = pt.rms > 0 ? Math.max(0.8, (pt.rms / 255) * maxAmp) : 0;
                    colors.push(`rgb(${pt.r}, ${pt.g}, ${pt.b})`);
                }
                count++;
            }

            const grad = ctx.createLinearGradient(0, 0, width, 0);
            for (let i = 0; i < count; i++) {
                const stop = Math.max(0, Math.min(1, xs[i] / width));
                grad.addColorStop(stop, colors[i]);
            }

            // 2. Внешний полупрозрачный слой Peak + тонкая чёткая обводка
            traceSymmetricEnvelope(ctx, xs, peakYs, count, centerY);
            ctx.save();
            ctx.globalAlpha = 0.28;
            ctx.fillStyle = grad;
            ctx.fill();
            ctx.globalAlpha = 0.58;
            ctx.lineWidth = pxPerSec < 5 ? 0.75 : 1.1;
            ctx.lineJoin = 'round';
            ctx.strokeStyle = grad;
            ctx.stroke();
            ctx.restore();

            // 3. Внутреннее плотное ядро RMS
            traceSymmetricEnvelope(ctx, xs, rmsYs, count, centerY);
            ctx.save();
            ctx.globalAlpha = 0.96;
            ctx.fillStyle = grad;
            ctx.fill();
            ctx.restore();

            // 4. Непроигранная часть строго справа от тонкой иглы плейхеда
            if (splitX < width) {
                ctx.save();
                ctx.beginPath();
                ctx.rect(splitX, 0, width - splitX, height);
                ctx.clip();
                ctx.globalCompositeOperation = 'source-atop';
                ctx.fillStyle = 'rgba(248, 249, 250, 0.72)';
                ctx.fillRect(splitX, 0, width - splitX, height);
                ctx.restore();
            }

            ctx.restore();
        }
    }


    // 5. Тонкая ось плейхеда + аккуратные микро-треугольники сверху и снизу
    ctx.save();
    ctx.fillStyle = 'rgba(55, 65, 81, 0.78)';
    ctx.strokeStyle = 'rgba(55, 65, 81, 0.55)';
    ctx.lineWidth = 1;

    // Вертикальная нить между стрелочками
    ctx.beginPath();
    ctx.moveTo(centerX, 8);
    ctx.lineTo(centerX, height - 8);
    ctx.stroke();

    // Верхний указатель (остриём вниз)
    ctx.beginPath();
    ctx.moveTo(centerX - 4, 2);
    ctx.lineTo(centerX + 4, 2);
    ctx.lineTo(centerX, 8);
    ctx.closePath();
    ctx.fill();

    // Нижний указатель (остриём вверх)
    ctx.beginPath();
    ctx.moveTo(centerX - 4, height - 2);
    ctx.lineTo(centerX + 4, height - 2);
    ctx.lineTo(centerX, height - 8);
    ctx.closePath();
    ctx.fill();
    ctx.restore();
}
