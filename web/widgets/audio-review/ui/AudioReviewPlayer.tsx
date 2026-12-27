'use client';

import React, { useEffect, useRef, useState } from 'react';
import { InteractiveWaveform } from '../InteractiveWaveform';

function formatTime(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return '0:00';
  const mins = Math.floor(sec / 60);
  const secs = Math.floor(sec % 60);
  return `${mins}:${String(secs).padStart(2, '0')}`;
}

export default function AudioReviewPlayer() {
  const audioRef = useRef<HTMLAudioElement>(null);
  const rafRef = useRef<number | null>(null);
  const isScrubbingRef = useRef(false);
  const wasPlayingBeforeScrubRef = useRef(false);

  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(254);

  const [volume, setVolume] = useState(0.85);
  const [isMuted, setIsMuted] = useState(false);

  useEffect(() => {
    const tick = () => {
      if (audioRef.current && !isScrubbingRef.current) {
        setCurrentTime(audioRef.current.currentTime);
      }
      rafRef.current = requestAnimationFrame(tick);
    };

    if (isPlaying) {
      rafRef.current = requestAnimationFrame(tick);
    } else if (rafRef.current !== null) {
      cancelAnimationFrame(rafRef.current);
      rafRef.current = null;
    }

    return () => {
      if (rafRef.current !== null) cancelAnimationFrame(rafRef.current);
    };
  }, [isPlaying]);

  useEffect(() => {
    if (!audioRef.current) return;
    audioRef.current.volume = isMuted ? 0 : volume;
    audioRef.current.muted = isMuted;
  }, [volume, isMuted]);

  const togglePlay = () => {
    const audio = audioRef.current;
    if (!audio) return;
    if (audio.paused) {
      audio.play().catch(() => { });
    } else {
      audio.pause();
    }
  };

  const toggleMute = () => {
    setIsMuted((prev) => {
      if (prev && volume === 0) setVolume(0.5);
      return !prev;
    });
  };

  const handleVolumeChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const nextVol = parseFloat(e.target.value);
    setVolume(nextVol);
    if (nextVol > 0 && isMuted) {
      setIsMuted(false);
    } else if (nextVol === 0) {
      setIsMuted(true);
    }
  };

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      const tag = document.activeElement?.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA') return;

      if (e.code === 'Space') {
        e.preventDefault();
        togglePlay();
      } else if (e.code === 'KeyM') {
        e.preventDefault();
        toggleMute();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  });

  const handleScrubStart = () => {
    const audio = audioRef.current;
    if (!audio) return;
    isScrubbingRef.current = true;
    wasPlayingBeforeScrubRef.current = !audio.paused;
    if (!audio.paused) {
      audio.pause();
    }
  };

  const handleSeek = (nextTime: number, isFinal = false) => {
    setCurrentTime(nextTime);
    const audio = audioRef.current;
    if (!audio) return;

    if (isFinal) {
      isScrubbingRef.current = false;
      audio.currentTime = nextTime;
      if (wasPlayingBeforeScrubRef.current) {
        audio.play().catch(() => { });
      }
    }
  };

  const effectiveVolume = isMuted ? 0 : volume;

  return (
    <div className="flex w-full flex-col items-center">
      {/* Сочная карточка комментария: крупная, белая с цветными акцентами, не серая */}
      <div className="w-full max-w-3xl px-3 sm:px-6 mb-3 pointer-events-auto">
        <form className="rounded-2xl bg-white p-3.5 sm:p-4 shadow-[0_8px_30px_-6px_rgba(15,23,42,0.10)] ring-1 ring-zinc-900/[0.08] transition-all focus-within:ring-2 focus-within:ring-indigo-600">
          <div className="mb-3 flex flex-wrap items-center gap-2">
            <button
              type="button"
              className="inline-flex items-center gap-1.5 cursor-pointer rounded-xl bg-indigo-50 px-3 py-1.5 text-xs sm:text-[13px] font-semibold text-indigo-700 tabular-nums transition hover:bg-indigo-100 active:scale-95"
            >
              <span className="h-1.5 w-1.5 rounded-full bg-indigo-600" />
              + Точка 1
            </button>

            <button
              type="button"
              className="inline-flex items-center gap-1.5 cursor-pointer rounded-xl bg-emerald-50 px-3 py-1.5 text-xs sm:text-[13px] font-semibold text-emerald-700 tabular-nums transition hover:bg-emerald-100 active:scale-95"
            >
              <span className="h-1.5 w-1.5 rounded-full bg-emerald-600" />
              + Точка 2
            </button>
          </div>

          <div className="flex items-center gap-3">
            <input
              type="text"
              placeholder="Напишите правку по таймкоду..."
              enterKeyHint="send"
              className="min-w-0 flex-1 bg-transparent py-1 text-sm sm:text-[15px] font-medium text-zinc-900 placeholder:font-normal placeholder:text-zinc-400 focus:outline-none"
            />

            <button
              type="submit"
              disabled
              aria-label="Отправить комментарий"
              className="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-xl bg-indigo-600 text-white text-base font-bold shadow-sm transition-all hover:bg-indigo-500 active:scale-95 disabled:cursor-default disabled:bg-zinc-100 disabled:text-zinc-400 disabled:shadow-none"
            >
              ↑
            </button>
          </div>
        </form>
      </div>

      {/* Волна: на мобилке во весь экран (w-full), на десктопе строго по ширине комментария (max-w-3xl) */}
      <div className="w-full sm:max-w-3xl sm:px-6 pointer-events-auto">
        <audio
          ref={audioRef}
          src="/mock-waveform/t3.mp3"
          preload="metadata"
          onLoadedMetadata={(e) => {
            const d = e.currentTarget.duration;
            if (Number.isFinite(d) && d > 0) setDuration(d);
          }}
          onPlay={() => setIsPlaying(true)}
          onPause={() => setIsPlaying(false)}
          onEnded={() => setIsPlaying(false)}
        />

        <InteractiveWaveform
          urls={{
            level0: '/mock-waveform/l0.bin',
            level1: '/mock-waveform/l1.bin',
            level2: '/mock-waveform/l2.bin',
          }}
          currentTime={currentTime}
          duration={duration}
          onScrubStart={handleScrubStart}
          onSeek={handleSeek}
          height={165}
        />
      </div>
      {/* Нижняя транспортная панель: прибита к дну (bottom-0), на мобилке во всю ширину, на ПК — по ширине комментария */}
      <div className="w-full sm:max-w-3xl sm:px-6 pointer-events-auto">
        <div className="grid grid-cols-1 sm:grid-cols-[1fr_auto_1fr] items-center h-16 sm:h-[68px] px-4 sm:px-6 bg-white sm:rounded-t-2xl border-t sm:border-x border-zinc-900/[0.08] shadow-[0_-6px_24px_-6px_rgba(15,23,42,0.07)] pb-[env(safe-area-inset-bottom)]">
          {/* Левая колонка-балансир для десктопа */}
          <div className="hidden sm:block" />

          {/* Центр: крупные цифры и сочная акцентная кнопка Play */}
          <div className="flex items-center gap-4 sm:gap-5 justify-self-center">
            <span className="w-14 sm:w-16 text-right font-sans text-sm sm:text-base font-bold text-zinc-900 tabular-nums tracking-tight whitespace-nowrap">
              {formatTime(currentTime)}
            </span>

            <button
              type="button"
              onClick={togglePlay}
              className="w-11 h-11 rounded-2xl bg-indigo-600 text-white hover:bg-indigo-500 active:scale-95 flex items-center justify-center transition cursor-pointer shrink-0 shadow-[0_4px_14px_rgba(79,70,229,0.35)]"
              title={isPlaying ? 'Пауза (Space)' : 'Играть (Space)'}
            >
              {isPlaying ? (
                <svg className="w-5 h-5 fill-current" viewBox="0 0 24 24">
                  <rect x="6" y="4.5" width="4.2" height="15" rx="2.1" />
                  <rect x="13.8" y="4.5" width="4.2" height="15" rx="2.1" />
                </svg>
              ) : (
                <svg className="w-5 h-5 fill-current ml-0.5" viewBox="0 0 24 24">
                  <path d="M6 4.8C6 3.6 7.3 2.9 8.3 3.5L19.1 10.7C20 11.3 20 12.7 19.1 13.3L8.3 20.5C7.3 21.1 6 20.4 6 19.2V4.8Z" />
                </svg>
              )}
            </button>

            <span
              className="w-14 sm:w-16 text-left font-sans text-sm sm:text-base font-medium text-zinc-400 tabular-nums tracking-tight whitespace-nowrap"
              title="Осталось до конца трека"
            >
              -{formatTime(Math.max(0, duration - currentTime))}
            </span>
          </div>

          {/* Правый угол: звук (только десктоп) */}
          <div className="hidden sm:flex items-center gap-2.5 justify-self-end">
            <button
              type="button"
              onClick={toggleMute}
              className="w-9 h-9 rounded-xl text-zinc-700 hover:text-indigo-600 hover:bg-indigo-50 active:scale-95 flex items-center justify-center transition cursor-pointer shrink-0"
              title={isMuted ? 'Включить звук (M)' : 'Выключить звук (M)'}
            >
              {effectiveVolume === 0 ? (
                <svg className="w-5 h-5" viewBox="0 0 24 24" fill="none">
                  <path
                    d="M11.5 5.2a1 1 0 0 1 1.5.86v11.88a1 1 0 0 1-1.5.86L7.2 16H4.5A1.5 1.5 0 0 1 3 14.5v-5A1.5 1.5 0 0 1 4.5 8h2.7l4.3-2.8Z"
                    fill="currentColor"
                  />
                  <path
                    d="M16.5 9.5l4 5m0-5l-4 5"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                  />
                </svg>
              ) : effectiveVolume < 0.5 ? (
                <svg className="w-5 h-5" viewBox="0 0 24 24" fill="none">
                  <path
                    d="M11.5 5.2a1 1 0 0 1 1.5.86v11.88a1 1 0 0 1-1.5.86L7.2 16H4.5A1.5 1.5 0 0 1 3 14.5v-5A1.5 1.5 0 0 1 4.5 8h2.7l4.3-2.8Z"
                    fill="currentColor"
                  />
                  <path
                    d="M16.2 9.2a4.2 4.2 0 0 1 0 5.6"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                  />
                </svg>
              ) : (
                <svg className="w-5 h-5" viewBox="0 0 24 24" fill="none">
                  <path
                    d="M11.5 5.2a1 1 0 0 1 1.5.86v11.88a1 1 0 0 1-1.5.86L7.2 16H4.5A1.5 1.5 0 0 1 3 14.5v-5A1.5 1.5 0 0 1 4.5 8h2.7l4.3-2.8Z"
                    fill="currentColor"
                  />
                  <path
                    d="M16.2 9.2a4.2 4.2 0 0 1 0 5.6M18.8 6.8a7.6 7.6 0 0 1 0 10.4"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                  />
                </svg>
              )}
            </button>

            <input
              type="range"
              min={0}
              max={1}
              step={0.01}
              value={effectiveVolume}
              onChange={handleVolumeChange}
              aria-label="Громкость"
              className="w-20 h-1.5 rounded-full appearance-none cursor-pointer accent-indigo-600 bg-zinc-200"
            />

            <span className="font-sans text-xs font-semibold tabular-nums text-zinc-600 w-9 text-right">
              {Math.round(effectiveVolume * 100)}%
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
