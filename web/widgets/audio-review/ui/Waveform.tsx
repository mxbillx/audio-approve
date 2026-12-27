"use client";

// Waveform — «скользящая лента» на canvas, как в диктофоне iOS: окно обзора
// фиксировано (50 с на ширину контейнера, по 25 с от центрального курсора),
// курсор стоит ровно по центру, а волна уезжает влево по мере игры —
// текущая секунда всегда проходит через центр независимо от общей длины
// трека. Лента тянется мышью/пальцем:
// сдвиг в пикселях пересчитывается в секунды и перематывает позицию (часы
// движка на время драга молчат, рестарт нод — один раз на pointerUp).
// Сыгранная часть слева от курсора залита ярче предстоящей. Невидимые
// хит-зоны правок едут вместе с лентой. Под волной — строка: прошедшее
// время, LUFS версии, остаток со знаком минус.

import { useEffect, useRef, useState } from "react";
import type { PointerEvent as ReactPointerEvent } from "react";
import { DEMO_PEAKS } from "../demo-peaks";
import { VERSIONS, format, usePlayerStore } from "../usePlayerStore";
import { CommentItem } from "./Comment";

const WINDOW_S = 50; // секунд в кадре: pixelsPerSecond = ширина / 50 (по 25 с от курсора)
const PEAKS_PER_S = 40; // плотность пиков демо (1400 точек на 35 с): иглы, не лепестки
const HEIGHT = 44; // высота ленты
const CURSOR_R = 1.5; // радиус кружков курсора на концах линии
// Максимальный пик — 88% высоты холста: почти вровень с кружками курсора.
const HALF_AMP = (HEIGHT * 0.88) / 2;
// Минимальная полуамплитуда от оси: в тихих паузах линия не исчезает.
const FLOOR = 1.5;

// Отрисовка одного кадра ленты: непрерывный симметричный полигон вверх и
// вниз от горизонтальной оси (без зазоров между точками); вершины соединены
// только прямыми отрезками lineTo — никакого сглаживания кривыми. Слева от
// центра — сыгранная часть ярче, справа — приглушённая; поверх — курсор.
function drawWave(canvas: HTMLCanvasElement, width: number, currentTime: number, peaks: number[]) {
  const dpr = window.devicePixelRatio || 1;
  const bw = Math.round(width * dpr);
  const bh = Math.round(HEIGHT * dpr);
  if (canvas.width !== bw || canvas.height !== bh) {
    canvas.width = bw;
    canvas.height = bh;
  }
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.lineJoin = "miter";
  ctx.clearRect(0, 0, width, HEIGHT);

  const pps = width / WINDOW_S;
  const cx = width / 2;
  const mid = HEIGHT / 2;
  const amplitude = (p: number) => Math.max(FLOOR, p * HALF_AMP);

  // Огибающая: пик бакета рисуется в его середине ((i + 0.5) / PEAKS_PER_S).
  // Максимум бакета — звук из всего интервала [i, i+1)/40 с; если ставить
  // его на начало бакета, вершина атаки возникает под курсором раньше, чем
  // звучит (плейхед «наезжает» на будущее). Центр убирает этот сдвиг.
  // Диапазон берём с запасом по краям, чтобы лента обрезалась холстом.
  const first = Math.max(0, Math.floor((currentTime - WINDOW_S / 2) * PEAKS_PER_S));
  const last = Math.min(peaks.length - 1, Math.ceil((currentTime + WINDOW_S / 2) * PEAKS_PER_S));
  const path = new Path2D();
  for (let i = first; i <= last; i++) {
    const x = cx + ((i + 0.5) / PEAKS_PER_S - currentTime) * pps;
    if (i === first) path.moveTo(x, mid - amplitude(peaks[i]));
    else path.lineTo(x, mid - amplitude(peaks[i]));
  }
  for (let i = last; i >= first; i--) {
    const x = cx + ((i + 0.5) / PEAKS_PER_S - currentTime) * pps;
    path.lineTo(x, mid + amplitude(peaks[i]));
  }
  path.closePath();

  // Сыгранная часть: градиент «горения» от начала трека к курсору. Ось —
  // экранная (лента едет — ось пересчитывается каждый кадр): у старта тихое
  // золото радиолампы, ближе к центру тёплый оранж аналогового перегруза,
  // прямо у плейхеда — сочный коралловый пик.
  const trackStartX = cx - currentTime * pps;
  const played = ctx.createLinearGradient(trackStartX, 0, cx, 0);
  played.addColorStop(0, "rgba(146, 64, 14, 0.55)");     // глубокий янтарно-бронзовый без серости (amber-800)
  played.addColorStop(0.65, "rgba(217, 119, 6, 0.85)");  // насыщенный благородный янтарь (amber-600)
  played.addColorStop(1, "rgba(254, 243, 199, 1)");
  ctx.save();
  ctx.beginPath();
  ctx.rect(0, 0, cx, HEIGHT);
  ctx.clip();
  ctx.fillStyle = played;
  ctx.fill(path);
  ctx.restore();
  ctx.save();
  ctx.beginPath();
  ctx.rect(cx, 0, width - cx, HEIGHT);
  ctx.clip();
  ctx.fillStyle = "rgba(231, 229, 228, 0.12)";
  ctx.fill(path);
  ctx.restore();

  // Курсор: линия 1.5px во всю высоту + кружки на концах, всегда по центру.
  ctx.fillStyle = "rgba(255, 255, 255, 0.9)";
  ctx.fillRect(cx - 0.75, 0, 1, HEIGHT);
  ctx.fillStyle = "#fff";
  ctx.beginPath();
  ctx.arc(cx, CURSOR_R, CURSOR_R, 0, Math.PI * 2);
  ctx.fill();
  ctx.beginPath();
  ctx.arc(cx, HEIGHT - CURSOR_R, CURSOR_R, 0, Math.PI * 2);
  ctx.fill();
}

export function Waveform() {
  const isPlaying = usePlayerStore((s) => s.isPlaying);
  const togglePlay = usePlayerStore((s) => s.togglePlay);
  const currentTime = usePlayerStore((s) => s.currentTime);
  const duration = usePlayerStore((s) => s.duration);
  const slots = usePlayerStore((s) => s.slots);
  const sounding = usePlayerStore((s) => s.sounding);
  const isComparing = usePlayerStore((s) => s.isComparing);
  const setDragging = usePlayerStore((s) => s.setDragging);
  const dragTo = usePlayerStore((s) => s.dragTo);
  const restartAtCurrent = usePlayerStore((s) => s.restartAtCurrent);

  const wrapRef = useRef<HTMLDivElement | null>(null);
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  // Точка старта драга: время считается от позиции, где взялись, — так
  // лента едет строго за пальцем, а не прыгает под него.
  const dragStart = useRef<{ x: number; time: number } | null>(null);
  const [width, setWidth] = useState(0);

  //
  const [commentText, setCommentText] = useState("");
  const [pointA, setPointA] = useState<number | null>(null);
  const [pointB, setPointB] = useState<number | null>(null);

  const sortedPoints = [pointA, pointB]
    .filter((v): v is number => v !== null)
    .sort((a, b) => a - b);

  const startTime = sortedPoints[0] ?? null;
  const endTime = sortedPoints[1] ?? null;

  const formatTime = (sec: number) => {
    const s = Math.max(0, Math.floor(sec));
    const mins = Math.floor(s / 60).toString().padStart(2, "0");
    const secs = (s % 60).toString().padStart(2, "0");
    return `${mins}:${secs}`;
  };

  const composerPlaceholder =
    startTime !== null && endTime !== null
      ? `Правка на ${formatTime(startTime)} – ${formatTime(endTime)}...`
      : startTime !== null
        ? `Правка на ${formatTime(startTime)}...`
        : "Общий комментарий к треку...";

  const handleCommentSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const trimmed = commentText.trim();
    if (!trimmed) return;

    // Читаем свежее состояние прямо в момент отправки, чтобы не зависеть от ререндеров
    const state = usePlayerStore.getState();
    console.log("Новая правка:", {
      text: trimmed,
      startTime,
      endTime,
      version: state.slots[state.sounding],
    });
    // TODO: сюда вызовешь экшен добавления комментария в стор / API

    setCommentText("");
    setPointA(null);
    setPointB(null);
  };

  //

  const version = slots[sounding];
  const peaks = DEMO_PEAKS[version];
  const frontVersion = VERSIONS[version];
  const remaining = Math.max(0, duration - currentTime);
  const pps = width / WINDOW_S;

  // Правки демо (BASE_NOTES) — по ним расставлены невидимые хит-зоны.
  const commentVersion = isComparing ? Math.min(slots.A, slots.B) : slots.A;

  // Ширина контейнера задаёт масштаб ленты (24 с в кадре); пересчитываем
  // на каждый ресайз — backing store холста обновится при отрисовке.
  useEffect(() => {
    const el = wrapRef.current;
    if (!el) return;
    const observer = new ResizeObserver(([entry]) => setWidth(entry.contentRect.width));
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  // Кадр ленты: позиция меняется на каждом тике движка и на шаге драга.
  useEffect(() => {
    if (canvasRef.current) drawWave(canvasRef.current, width, currentTime, peaks);
  }, [currentTime, width, peaks]);

  const endDrag = (e: ReactPointerEvent<HTMLDivElement>) => {
    if (!dragStart.current) return;
    dragStart.current = null;
    setDragging(false);
    // capture мог не установиться (быстрый тап) — бросок здесь не должен
    // отменить рестарт ниже
    try {
      e.currentTarget.releasePointerCapture(e.pointerId);
    } catch {
      // нечего отпускать — не страшно
    }
    // Во время драга двигалась только позиция; рестарт нод — один раз здесь.
    restartAtCurrent();
  };

  return (
    <>
      <div className="mb-12 flex flex-col gap-2">
        <CommentItem></CommentItem>
      </div>
      {/* Маска мягко растворяет ленту у краёв холста; курсор по центру её
          не задевает (12%..88% — зона полной непрозрачности). */}
      <form
        onSubmit={handleCommentSubmit}
        className="mb-3 rounded-2xl bg-white/[0.04] p-2.5 transition-colors focus-within:bg-white/[0.06]"
      >
        <div className="mb-2 flex items-center gap-2 px-1">
          {/* Точка 1 */}
          <div className="inline-flex items-center rounded-full bg-white/[0.06] text-xs">
            <button
              type="button"
              onClick={() => setPointA(Math.round(usePlayerStore.getState().currentTime))}
              className="cursor-pointer px-2.5 py-1 font-mono tabular-nums text-zinc-300 transition-colors hover:text-white"
            >
              {pointA !== null ? `Точка 1: ${formatTime(pointA)}` : "+ Точка 1"}
            </button>
            {pointA !== null && (
              <button
                type="button"
                onClick={() => setPointA(null)}
                aria-label="Сбросить точку 1"
                className="cursor-pointer pr-2 text-zinc-500 hover:text-white"
              >
                ×
              </button>
            )}
          </div>

          {/* Точка 2 */}
          <div className="inline-flex items-center rounded-full bg-white/[0.06] text-xs">
            <button
              type="button"
              onClick={() => setPointB(Math.round(usePlayerStore.getState().currentTime))}
              className="cursor-pointer px-2.5 py-1 font-mono tabular-nums text-zinc-300 transition-colors hover:text-white"
            >
              {pointB !== null ? `Точка 2: ${formatTime(pointB)}` : "+ Точка 2"}
            </button>
            {pointB !== null && (
              <button
                type="button"
                onClick={() => setPointB(null)}
                aria-label="Сбросить точку 2"
                className="cursor-pointer pr-2 text-zinc-500 hover:text-white"
              >
                ×
              </button>
            )}
          </div>
        </div>

        <div className="flex items-center gap-2">
          <input
            type="text"
            value={commentText}
            onChange={(e) => setCommentText(e.target.value)}
            placeholder={composerPlaceholder}
            enterKeyHint="send"
            className="min-w-0 flex-1 bg-transparent px-1.5 py-1 text-[13px] text-white placeholder:text-zinc-500 focus:outline-none"
          />

          <button
            type="submit"
            disabled={!commentText.trim()}
            aria-label="Отправить комментарий"
            className="flex h-7 w-7 shrink-0 cursor-pointer items-center justify-center rounded-full bg-white text-black transition-all disabled:cursor-default disabled:bg-white/10 disabled:text-zinc-500"
          >
            ↑
          </button>
        </div>
      </form>

      <div
        ref={wrapRef}
        className="relative mt-3 h-24 touch-none cursor-grab active:cursor-grabbing [mask-image:linear-gradient(to_right,transparent,black_12%,black_88%,transparent)]"
        onPointerDown={(e) => {
          dragStart.current = { x: e.clientX, time: usePlayerStore.getState().currentTime };
          setDragging(true);
          // Захват нужен, чтобы тянуть ленту, не отрывая указатель от холста;
          // синтетическим указателям захватить нечего.
          try {
            e.currentTarget.setPointerCapture(e.pointerId);
          } catch {
            // без захвата перетаскивание всё равно работает
          }
        }}
        onPointerMove={(e) => {
          const start = dragStart.current;
          if (!start || pps <= 0) return;
          // Лента едет за пальцем: тянув влево, мотаем вперёд. Границы
          // трека — жёсткий кламп: лента не уезжает за 00:00 и за конец.
          const deltaS = (e.clientX - start.x) / pps;
          dragTo(Math.max(0, Math.min(duration, start.time - deltaS)));
        }}
        onPointerUp={endDrag}
        onPointerCancel={endDrag}
      >

        <canvas ref={canvasRef} aria-hidden className="block h-24 w-full" />
      </div>


      <div className="mt-2 flex items-center justify-between text-xs font-mono tabular-nums">
        <span className="text-zinc-300">{format(currentTime)}</span>
        <button
          type="button"
          aria-label={isPlaying ? "Пауза" : "Воспроизвести"}
          onClick={togglePlay}
          className="hit-44 flex size-9 items-center justify-center text-white transition-transform active:scale-[0.97]"
        >
          {isPlaying ? (
            <SharpPauseIcon className="size-5 fill-current" />
          ) : (
            <SharpPlayIcon className="ml-0.5 size-5 fill-current" />
          )}
        </button>
        <span className="text-zinc-400">-{format(remaining)}</span>
      </div>
    </>
  );
}

{/* Острый Play (как в Apple Music / Samply) */ }
export const SharpPlayIcon = ({ className }: { className?: string }) => (
  <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
    <path d="M6.5 4.2c0-.8.9-1.3 1.6-.9l11.4 7.8c.6.4.6 1.4 0 1.8L8.1 20.7c-.7.4-1.6-.1-1.6-.9V4.2z" />
  </svg>
);

{/* Острый Pause */ }
export const SharpPauseIcon = ({ className }: { className?: string }) => (
  <svg viewBox="0 0 24 24" fill="currentColor" className={className}>
    <rect x="6" y="4" width="4.5" height="16" rx="1" />
    <rect x="13.5" y="4" width="4.5" height="16" rx="1" />
  </svg>
);
