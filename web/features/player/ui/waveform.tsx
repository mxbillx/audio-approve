"use client";

import { useCallback, useRef, useState, type PointerEvent } from "react";
import type { WaveformData, WaveformMarker } from "../api/contracts";

export type { WaveformMarker };

type Props = {
    waveform?: WaveformData;
    currentTime: number;
    duration: number;
    markers?: WaveformMarker[];
    showTimeAxis?: boolean;
    onSeek: (timeSec: number) => void;
    onMarkerClick?: (marker: WaveformMarker) => void;
};

function buildEnvelope(
    data: WaveformData | undefined,
    pointCount: number
): { peaks: Float32Array; rms: Float32Array } {
    const peaks = new Float32Array(pointCount);
    const rms = new Float32Array(pointCount);

    if (!data || data.peaks.length === 0 || pointCount <= 0) {
        peaks.fill(0.06);
        rms.fill(0.035);
        return { peaks, rms };
    }

    const srcLen = data.peaks.length;
    const step = srcLen / pointCount;
    const tanhNorm = Math.tanh(1.25);

    for (let i = 0; i < pointCount; i++) {
        const start = Math.floor(i * step);
        const end = Math.max(start + 1, Math.floor((i + 1) * step));
        const count = end - start;

        let maxPeak = 0;
        let sumPeak = 0;
        let sumRms = 0;

        for (let j = start; j < end && j < srcLen; j++) {
            const p = Math.min(1, data.peaks[j]);
            if (p > maxPeak) maxPeak = p;
            sumPeak += p;
            sumRms += data.rms[j];
        }

        const avgPeak = sumPeak / count;
        const rawPeak = maxPeak * 0.8 + avgPeak * 0.2;
        const softPeak = Math.tanh(rawPeak * 1.25) / tanhNorm;

        const avgRms = sumRms / count;
        const liftedRms = Math.min(softPeak * 0.85, Math.pow(avgRms, 0.85));

        peaks[i] = Math.max(0.04, softPeak);
        rms[i] = Math.max(0.02, liftedRms);
    }

    const smoothRms = new Float32Array(pointCount);
    const radius = Math.max(1, Math.floor(pointCount / 250));
    for (let i = 0; i < pointCount; i++) {
        let acc = 0;
        let cnt = 0;
        for (let k = -radius; k <= radius; k++) {
            const idx = i + k;
            if (idx >= 0 && idx < pointCount) {
                acc += rms[idx];
                cnt++;
            }
        }
        smoothRms[i] = acc / cnt;
    }

    return { peaks, rms: smoothRms };
}

function drawPolygonEnvelope(
    ctx: CanvasRenderingContext2D,
    values: Float32Array,
    width: number,
    midY: number,
    maxHalfH: number
) {
    const len = values.length;
    if (len < 2) return;

    const stepX = width / (len - 1);

    ctx.beginPath();
    ctx.moveTo(0, midY - values[0] * maxHalfH);

    // Верхний контур: строгий вертикальный пик + симметричная микро-впадина между пиками
    for (let i = 0; i < len - 1; i++) {
        const xCurr = i * stepX;
        const xNext = (i + 1) * stepX;
        const xMid = (xCurr + xNext) * 0.5;

        const valley = Math.min(values[i], values[i + 1]) * 0.82;
        ctx.lineTo(xMid, midY - valley * maxHalfH);
        ctx.lineTo(xNext, midY - values[i + 1] * maxHalfH);
    }

    // Нижний зеркальный контур
    ctx.lineTo(width, midY + values[len - 1] * maxHalfH);
    for (let i = len - 1; i > 0; i--) {
        const xCurr = i * stepX;
        const xPrev = (i - 1) * stepX;
        const xMid = (xCurr + xPrev) * 0.5;

        const valley = Math.min(values[i], values[i - 1]) * 0.82;
        ctx.lineTo(xMid, midY + valley * maxHalfH);
        ctx.lineTo(xPrev, midY + values[i - 1] * maxHalfH);
    }

    ctx.closePath();
    ctx.fill();
}

// Плавный силуэт через кривые Безье для внутреннего тела (RMS)
function drawSmoothPolygonEnvelope(
    ctx: CanvasRenderingContext2D,
    values: Float32Array,
    width: number,
    midY: number,
    maxHalfH: number
) {
    const len = values.length;
    if (len < 3) return;

    const getX = (i: number) => (i / (len - 1)) * width;

    ctx.beginPath();
    ctx.moveTo(0, midY - values[0] * maxHalfH);

    for (let i = 1; i < len - 1; i++) {
        const xCurr = getX(i);
        const yCurr = midY - values[i] * maxHalfH;
        const xNext = getX(i + 1);
        const yNext = midY - values[i + 1] * maxHalfH;
        const xc = (xCurr + xNext) / 2;
        const yc = (yCurr + yNext) / 2;
        ctx.quadraticCurveTo(xCurr, yCurr, xc, yc);
    }
    ctx.lineTo(width, midY - values[len - 1] * maxHalfH);

    ctx.lineTo(width, midY + values[len - 1] * maxHalfH);
    for (let i = len - 2; i >= 1; i--) {
        const xCurr = getX(i);
        const yCurr = midY + values[i] * maxHalfH;
        const xPrev = getX(i - 1);
        const yPrev = midY + values[i - 1] * maxHalfH;
        const xc = (xCurr + xPrev) / 2;
        const yc = (yCurr + yPrev) / 2;
        ctx.quadraticCurveTo(xCurr, yCurr, xc, yc);
    }
    ctx.lineTo(0, midY + values[0] * maxHalfH);

    ctx.closePath();
    ctx.fill();
}

function drawWaveLayer(
    canvas: HTMLCanvasElement,
    width: number,
    height: number,
    color: string,
    waveform?: WaveformData
) {
    const dpr = window.devicePixelRatio || 1;
    canvas.width = width * dpr;
    canvas.height = height * dpr;

    const ctx = canvas.getContext("2d");
    if (!ctx) return;

    ctx.scale(dpr, dpr);
    ctx.clearRect(0, 0, width, height);

    // ~170 точек на телефоне (375px) и ~550 на десктопе — чёткая ритмика без ряби
    const pointCount = Math.max(150, Math.min(600, Math.floor(width / 2.2)));
    const { peaks, rms } = buildEnvelope(waveform, pointCount);

    const midY = height / 2;
    const maxHalfH = height * 0.46;

    ctx.fillStyle = color;

    // 1. Внешний силуэт (Peaks) — острые транзиенты без отломленных трапеций
    ctx.globalAlpha = 0.45;
    ctx.lineJoin = "round";
    drawPolygonEnvelope(ctx, peaks, width, midY, maxHalfH);

    // 2. Внутренний силуэт (RMS) — плавное дышащее тело трека
    ctx.globalAlpha = 0.95;
    drawSmoothPolygonEnvelope(ctx, rms, width, midY, maxHalfH);


    ctx.globalAlpha = 1;
}
export function Waveform({
    waveform,
    currentTime,
    duration,
    markers = [],
    showTimeAxis = false,
    onSeek,
    onMarkerClick,
}: Props) {
    const containerRef = useRef<HTMLDivElement>(null);
    const [scrubTime, setScrubTime] = useState<number | null>(null);

    const displayTime = scrubTime ?? currentTime;
    const progressPct =
        duration > 0 ? Math.max(0, Math.min(100, (displayTime / duration) * 100)) : 0;

    const bindCanvases = useCallback(
        (container: HTMLDivElement | null) => {
            containerRef.current = container;
            if (!container) return;

            const unplayedCanvas = container.querySelector<HTMLCanvasElement>(
                "[data-wave='unplayed']"
            );
            const playedCanvas = container.querySelector<HTMLCanvasElement>(
                "[data-wave='played']"
            );
            if (!unplayedCanvas || !playedCanvas) return;

            const render = () => {
                const width = Math.floor(container.clientWidth);
                if (width <= 0) return;

                const styles = getComputedStyle(container);
                const unplayedColor =
                    styles.getPropertyValue("--player-stroke").trim() || "#605044";
                const playedColor =
                    styles.getPropertyValue("--play-bg").trim() || "#FFA77A";

                drawWaveLayer(unplayedCanvas, width, 76, unplayedColor, waveform);
                drawWaveLayer(playedCanvas, width, 76, playedColor, waveform);
            };

            render();

            const resizeObserver = new ResizeObserver(render);
            resizeObserver.observe(container);

            const themeObserver = new MutationObserver(render);
            themeObserver.observe(document.documentElement, {
                attributes: true,
                attributeFilter: ["data-theme"],
            });

            return () => {
                resizeObserver.disconnect();
                themeObserver.disconnect();
            };
        },
        [waveform]
    );

    const calcTimeFromPointer = (clientX: number): number => {
        const el = containerRef.current;
        if (!el || duration <= 0) return 0;
        const rect = el.getBoundingClientRect();
        const ratio = Math.max(0, Math.min(1, (clientX - rect.left) / rect.width));
        return ratio * duration;
    };

    const handlePointerDown = (e: PointerEvent<HTMLDivElement>) => {
        if (duration <= 0) return;
        e.currentTarget.setPointerCapture(e.pointerId);
        setScrubTime(calcTimeFromPointer(e.clientX));
    };

    const handlePointerMove = (e: PointerEvent<HTMLDivElement>) => {
        if (scrubTime === null) return;
        setScrubTime(calcTimeFromPointer(e.clientX));
    };

    const handlePointerUp = () => {
        if (scrubTime === null) return;
        onSeek(scrubTime);
        setScrubTime(null);
    };

    const axisTicks =
        showTimeAxis && duration > 0
            ? Array.from({ length: 6 }, (_, i) => (duration * i) / 5)
            : [];

    return (
        <div className="relative flex flex-col select-none">
            {/* Легенда Peaks / RMS справа сверху */}
            <div className="mb-1 flex items-center justify-end gap-3 px-5 text-[11px] font-medium text-player-muted sm:px-8">
                <span className="inline-flex items-center gap-1.5">
                    <span className="h-1.5 w-3 rounded-full bg-play-bg/45" />
                    <span>Peaks</span>
                </span>
                <span className="inline-flex items-center gap-1.5">
                    <span className="h-1.5 w-3 rounded-full bg-play-bg" />
                    <span>RMS</span>
                </span>
            </div>

            {/* Ряд маркеров прямо над волной */}
            <div className="relative h-8 w-full">
                {duration > 0 &&
                    markers.map((m) => {
                        const leftPct = Math.max(
                            2,
                            Math.min(98, (m.timestampMs / 1000 / duration) * 100)
                        );
                        const mins = Math.floor(m.timestampMs / 60000);
                        const secs = Math.floor((m.timestampMs % 60000) / 1000);
                        const label = `${String(mins).padStart(2, "0")}:${String(secs).padStart(2, "0")}`;

                        return (
                            <button
                                key={m.id}
                                type="button"
                                onClick={(e) => {
                                    e.stopPropagation();
                                    onSeek(m.timestampMs / 1000);
                                    onMarkerClick?.(m);
                                }}
                                style={{ left: `${leftPct}%` }}
                                className={`group absolute -translate-x-1/2 font-sans transition-transform hover:scale-110 ${m.count > 1
                                    ? `bottom-1 flex size-7 items-center justify-center rounded-full border-[1.5px] text-[12px] font-bold tabular-nums shadow-md ${m.active
                                        ? "border-play-bg bg-play-bg text-play-ink"
                                        : "border-play-bg/80 bg-player text-player-text"
                                    }`
                                    : "bottom-2 flex flex-col items-center gap-1"
                                    }`}
                            >
                                {m.count === 1 && (
                                    <>
                                        <span
                                            className={`text-[10px] font-semibold tabular-nums transition-opacity ${m.active
                                                ? "text-player-text opacity-100"
                                                : "text-player-muted opacity-0 group-hover:opacity-100"
                                                }`}
                                        >
                                            {label}
                                        </span>
                                        <span
                                            className={`size-2 rounded-full ${m.active
                                                ? "scale-125 bg-play-bg"
                                                : "bg-player-muted"
                                                }`}
                                        />
                                    </>
                                )}
                                {m.count > 1 ? m.count : null}
                            </button>
                        );
                    })}
            </div>

            {/* Интерактивная область волны (76px) от края до края */}
            <div
                ref={bindCanvases}
                onPointerDown={handlePointerDown}
                onPointerMove={handlePointerMove}
                onPointerUp={handlePointerUp}
                onPointerCancel={handlePointerUp}
                className="relative h-[76px] w-full cursor-pointer touch-none"
            >
                <canvas
                    data-wave="unplayed"
                    className="pointer-events-none absolute inset-0 block h-[76px] w-full"
                />

                <canvas
                    data-wave="played"
                    style={{ clipPath: `inset(0 ${100 - progressPct}% 0 0)` }}
                    className="pointer-events-none absolute inset-0 block h-[76px] w-full"
                />

                {/* Вертикальный ползунок (Playhead) */}
                <div
                    style={{ left: `${progressPct}%` }}
                    className="pointer-events-none absolute inset-y-0 -translate-x-1/2"
                >
                    <span className="absolute -top-1.5 left-1/2 size-3 -translate-x-1/2 rounded-full border-2 border-player bg-play-bg shadow-xs" />
                    <div className="h-full w-[1.5px] bg-play-bg" />
                </div>
            </div>

            {/* Временная шкала под волной на десктопе (00:00 — 02:36) */}
            {axisTicks.length > 0 && (
                <div className="mt-1.5 flex items-center justify-between px-8 font-sans text-[11px] tabular-nums text-player-muted">
                    {axisTicks.map((sec, idx) => {
                        const m = Math.floor(sec / 60);
                        const s = Math.floor(sec % 60);
                        return (
                            <span key={idx}>
                                {String(m).padStart(2, "0")}:{String(s).padStart(2, "0")}
                            </span>
                        );
                    })}
                </div>
            )}
        </div>
    );
}
