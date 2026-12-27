'use client';

import React, { useEffect, useRef, useState } from 'react';
import { renderWaveformCanvas } from './renderWaveformCanvas';
import { useWaveformLevels } from './useWaveformLevels';
import { WAVEFORM_LEGEND, WaveformUrls } from './waveformTypes';

interface InteractiveWaveformProps {
    urls: WaveformUrls;
    currentTime: number;
    duration: number;
    onSeek: (timeSec: number, isFinal?: boolean) => void;
    height?: number;
    onScrubStart?: () => void;
    playbackRate?: number;
}

export const InteractiveWaveform: React.FC<InteractiveWaveformProps> = ({
    urls,
    currentTime,
    duration,
    onSeek,
    height = 128,
    onScrubStart,
    playbackRate = 1
}) => {
    const containerRef = useRef<HTMLDivElement>(null);
    const canvasRef = useRef<HTMLCanvasElement>(null);

    const { levels, isLoading } = useWaveformLevels(urls);

    const [pxPerSec, setPxPerSec] = useState<number>(36);
    const [containerWidth, setContainerWidth] = useState<number>(0);

    const isDraggingRef = useRef(false);
    const dragStartXRef = useRef(0);
    const dragStartTimeRef = useRef(0);

    useEffect(() => {
        const el = containerRef.current;
        if (!el) return;

        const preventScroll = (e: TouchEvent) => {
            e.preventDefault();
        };

        el.addEventListener('touchmove', preventScroll, { passive: false });
        return () => el.removeEventListener('touchmove', preventScroll);
    }, []);

    useEffect(() => {
        const el = containerRef.current;
        if (!el) return;

        const observer = new ResizeObserver((entries) => {
            const w = entries[0]?.contentRect.width ?? 0;
            if (w > 0) {
                setContainerWidth(w);
                const defaultWindowSec = w < 768 ? 30 : 60;
                setPxPerSec(Math.max(0.3, Math.min(200, w / defaultWindowSec)));
            }
        });

        observer.observe(el);
        return () => observer.disconnect();
    }, []);

    useEffect(() => {
        const canvas = canvasRef.current;
        if (!canvas || containerWidth === 0) return;

        const ctx = canvas.getContext('2d');
        if (!ctx) return;

        const dpr = window.devicePixelRatio || 1;
        const targetW = Math.round(containerWidth * dpr);
        const targetH = Math.round(height * dpr);

        if (canvas.width !== targetW || canvas.height !== targetH) {
            canvas.width = targetW;
            canvas.height = targetH;
        }

        ctx.save();
        ctx.scale(dpr, dpr);

        renderWaveformCanvas({
            ctx,
            width: containerWidth,
            height,
            levels,
            currentTime,
            duration,
            pxPerSec,
            playbackRate,
        });

        ctx.restore();
    }, [levels, currentTime, duration, pxPerSec, containerWidth, height]);

    // Рефы для расчёта скорости и инерции после отпускания
    const lastMoveXRef = useRef(0);
    const lastMoveTsRef = useRef(0);
    const velocityPxPerMsRef = useRef(0);
    const inertiaRafRef = useRef<number | null>(null);

    const stopInertia = () => {
        if (inertiaRafRef.current !== null) {
            cancelAnimationFrame(inertiaRafRef.current);
            inertiaRafRef.current = null;
        }
    };

    useEffect(() => {
        return () => stopInertia();
    }, []);

    const handlePointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
        if (duration <= 0) return;
        stopInertia(); // если волна ещё катилась по инерции — мгновенно ловим её пальцем

        isDraggingRef.current = true;
        dragStartXRef.current = e.clientX;
        dragStartTimeRef.current = currentTime;

        lastMoveXRef.current = e.clientX;
        lastMoveTsRef.current = performance.now();
        velocityPxPerMsRef.current = 0;

        e.currentTarget.setPointerCapture(e.pointerId);
        onScrubStart?.();
    };

    const handlePointerMove = (e: React.PointerEvent<HTMLDivElement>) => {
        if (!isDraggingRef.current || duration <= 0) return;

        const now = performance.now();
        const dt = now - lastMoveTsRef.current;
        if (dt > 0) {
            // Сглаживаем мгновенную скорость (px/ms), чтобы убрать шум сенсора
            const instantVel = (e.clientX - lastMoveXRef.current) / dt;
            velocityPxPerMsRef.current = velocityPxPerMsRef.current * 0.4 + instantVel * 0.6;
            lastMoveXRef.current = e.clientX;
            lastMoveTsRef.current = now;
        }

        const dx = e.clientX - dragStartXRef.current;
        const nextTime = Math.max(0, Math.min(duration, dragStartTimeRef.current - dx / pxPerSec));
        onSeek(nextTime, false);
    };

    const handlePointerUp = (e: React.PointerEvent<HTMLDivElement>) => {
        if (!isDraggingRef.current) return;
        isDraggingRef.current = false;
        e.currentTarget.releasePointerCapture(e.pointerId);

        const dx = e.clientX - dragStartXRef.current;
        let simTime = Math.max(0, Math.min(duration, dragStartTimeRef.current - dx / pxPerSec));

        // Если палец стоял на месте > 80 мс перед отпусканием — инерцию не запускаем
        const idleTime = performance.now() - lastMoveTsRef.current;
        let vel = idleTime > 80 ? 0 : velocityPxPerMsRef.current;

        // Порог скорости (0.15 px/ms): медленный скраббинг останавливается сразу, быстрый свайп катится по инерции
        if (Math.abs(vel) < 0.15) {
            onSeek(simTime, true);
            return;
        }

        let prevTs = performance.now();
        const stepInertia = (now: number) => {
            const dt = Math.min(32, now - prevTs); // защита от скачков при лаге кадра
            prevTs = now;

            // Коэффициент трения (0.92 за кадр 16мс — мягкая студийная инерция)
            const friction = Math.pow(0.92, dt / 16.67);
            vel *= friction;

            simTime = Math.max(0, Math.min(duration, simTime - (vel * dt) / pxPerSec));

            // Останавливаемся, если скорость упала или упёрлись в начало/конец трека
            if (Math.abs(vel) < 0.02 || simTime <= 0 || simTime >= duration) {
                inertiaRafRef.current = null;
                onSeek(simTime, true);
                return;
            }

            onSeek(simTime, false);
            inertiaRafRef.current = requestAnimationFrame(stepInertia);
        };

        inertiaRafRef.current = requestAnimationFrame(stepInertia);
    };

    const handleWheel = (e: React.WheelEvent<HTMLDivElement>) => {
        e.preventDefault();
        const zoomFactor = e.deltaY < 0 ? 1.18 : 1 / 1.18;
        setPxPerSec((prev) => Math.max(0.3, Math.min(280, prev * zoomFactor)));
    };

    const presets = [
        { label: '1м', windowSec: 60 },
        { label: '30с', windowSec: 30 },
        { label: '15с', windowSec: 15 },
    ];

    const [showLegend, setShowLegend] = useState(false);

    useEffect(() => {
        if (!showLegend) return;
        const timer = setTimeout(() => setShowLegend(false), 5000);
        return () => clearTimeout(timer);
    }, [showLegend]);

    return (
        <div className="w-full pt-2 pb-0 select-none">
            <div
                ref={containerRef}
                onPointerDown={handlePointerDown}
                onPointerMove={handlePointerMove}
                onPointerUp={handlePointerUp}
                className="relative w-full select-none cursor-grab active:cursor-grabbing"
                style={{
                    height,
                    touchAction: 'none',
                    userSelect: 'none',
                    maskImage:
                        'linear-gradient(to right, transparent 0px, black 14px, black calc(100% - 14px), transparent 100%)',
                    WebkitMaskImage:
                        'linear-gradient(to right, transparent 0px, black 14px, black calc(100% - 14px), transparent 100%)',
                }}
            >
                <canvas ref={canvasRef} className="block w-full h-full" />
            </div>


        </div>
    );
};

