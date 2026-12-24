'use client';

import React, { useEffect, useRef, useState } from 'react';
import { StudioWaveformPlayer } from '../StudioWaveformPlayer';

const PLAYBACK_RATES = [
  { label: '0.25×', rate: 0.25, title: 'Замедление в 4 раза (1/4)' },
  { label: '0.5×', rate: 0.5, title: 'Замедление в 2 раза (1/2)' },
  { label: '1×', rate: 1, title: 'Обычная скорость' },
] as const;

function formatTime(sec: number): string {
  if (!Number.isFinite(sec) || sec < 0) return '00:00.0';
  const mins = Math.floor(sec / 60);
  const secs = Math.floor(sec % 60);
  const tenths = Math.floor((sec % 1) * 10);
  return `${String(mins).padStart(2, '0')}:${String(secs).padStart(2, '0')}.${tenths}`;
}

export default function AudioReviewPlayer() {
  const audioRef = useRef<HTMLAudioElement>(null);
  const rafRef = useRef<number | null>(null);
  const isScrubbingRef = useRef(false);
  const wasPlayingBeforeScrubRef = useRef(false);

  const [isPlaying, setIsPlaying] = useState(false);
  const [currentTime, setCurrentTime] = useState(0);
  const [duration, setDuration] = useState(105);
  const [playbackRate, setPlaybackRate] = useState<number>(1);

  const [volume, setVolume] = useState(0.85);
  const [isMuted, setIsMuted] = useState(false);

  // Плавное обновление времени 60 FPS (волна сама замедляется пропорционально playbackRate)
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

  // Синхронизация громкости
  useEffect(() => {
    if (!audioRef.current) return;
    audioRef.current.volume = isMuted ? 0 : volume;
    audioRef.current.muted = isMuted;
  }, [volume, isMuted]);

  // Синхронизация скорости воспроизведения и сохранение тональности (pitch)
  useEffect(() => {
    const audio = audioRef.current;
    if (!audio) return;
    audio.playbackRate = playbackRate;
    audio.preservesPitch = true;
  }, [playbackRate]);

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

  // Горячие клавиши: Space — Play/Pause, M — Mute, S — цикл скорости (1× -> 0.5× -> 0.25×)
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
      } else if (e.code === 'KeyS') {
        e.preventDefault();
        setPlaybackRate((prev) => (prev === 1 ? 0.5 : prev === 0.5 ? 0.25 : 1));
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
    <div className="w-full space-y-2">
      <audio
        ref={audioRef}
        src="/mock-waveform/t1.mp3"
        preload="metadata"
        onLoadedMetadata={(e) => {
          const d = e.currentTarget.duration;
          if (Number.isFinite(d) && d > 0) setDuration(d);
        }}
        onPlay={() => setIsPlaying(true)}
        onPause={() => setIsPlaying(false)}
        onEnded={() => setIsPlaying(false)}
      />

      <StudioWaveformPlayer
        urls={{
          level0: '/mock-waveform/l0.bin',
          level1: '/mock-waveform/l1.bin',
          level2: '/mock-waveform/l2.bin',
        }}
        currentTime={currentTime}
        duration={duration}
        onScrubStart={handleScrubStart}
        onSeek={handleSeek}
        playbackRate={playbackRate}
      />

      {/* Нижняя транспортная панель: Скорость слева | Время + Play + Осталось по центру | Звук справа */}
      <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-2 w-full px-4 sm:px-6">
        {/* Левый угол: на мобилке 1 циклическая кнопка (чтобы Play стоял строго по центру), на ПК — 3 кнопки */}
        <div className="flex items-center justify-self-start">
          {/* Мобилка (< 640px): одна кнопка-переключатель 1× -> 0.5× -> 0.25× */}
          <button
            type="button"
            onClick={() => setPlaybackRate((prev) => (prev === 1 ? 0.5 : prev === 0.5 ? 0.25 : 1))}
            title="Переключить скорость (1× → 0.5× → 0.25×)"
            className={`sm:hidden px-2 py-1 rounded-lg font-mono text-[11px] tabular-nums transition cursor-pointer ${playbackRate < 1
              ? 'bg-amber-500/15 text-amber-700 font-semibold'
              : 'bg-zinc-900/[0.05] text-zinc-700 font-medium'
              }`}
          >
            {playbackRate}×
          </button>

          {/* Десктоп (>= 640px): все 3 скорости рядом */}
          <div className="hidden sm:flex items-center gap-1">
            {PLAYBACK_RATES.map((item) => {
              const isActive = playbackRate === item.rate;
              return (
                <button
                  key={item.rate}
                  type="button"
                  onClick={() => setPlaybackRate(item.rate)}
                  title={`${item.title} (клавиша S)`}
                  className={`px-2 py-1 rounded-lg font-mono text-xs tabular-nums transition cursor-pointer ${isActive
                    ? item.rate < 1
                      ? 'bg-amber-500/15 text-amber-700 font-semibold'
                      : 'bg-zinc-900/[0.07] text-zinc-800 font-semibold'
                    : 'text-zinc-400 hover:text-zinc-700 hover:bg-zinc-900/[0.03]'
                    }`}
                >
                  {item.label}
                </button>
              );
            })}
          </div>
        </div>


        {/* Строго по центру: равные блоки времени по бокам от Play */}
        <div className="flex items-center gap-2.5 sm:gap-3.5 justify-self-center">
          <span className="w-16 sm:w-20 text-right font-mono text-xs sm:text-sm font-semibold text-zinc-700 tabular-nums whitespace-nowrap">
            {formatTime(currentTime)}
          </span>

          <button
            type="button"
            onClick={togglePlay}
            className="w-8 h-8 rounded-lg text-zinc-700 hover:text-zinc-900 hover:bg-zinc-900/[0.05] active:scale-95 flex items-center justify-center transition cursor-pointer shrink-0"
            title={isPlaying ? 'Пауза (Space)' : 'Играть (Space)'}
          >
            {isPlaying ? (
              <svg className="w-4 h-4 fill-current" viewBox="0 0 24 24">
                <rect x="6" y="4" width="4" height="16" rx="1.2" />
                <rect x="14" y="4" width="4" height="16" rx="1.2" />
              </svg>
            ) : (
              <svg className="w-4 h-4 fill-current ml-0.5" viewBox="0 0 24 24">
                <path d="M7 4.5v15l12.5-7.5z" />
              </svg>
            )}
          </button>

          <span
            className="w-16 sm:w-20 text-left font-mono text-xs sm:text-sm text-zinc-400 tabular-nums whitespace-nowrap"
            title="Осталось до конца трека"
          >
            -{formatTime(Math.max(0, duration - currentTime))}
          </span>
        </div>

        {/* Правый угол: звук */}
        <div className="flex items-center gap-2 justify-self-end">
          <button
            type="button"
            onClick={toggleMute}
            className="w-8 h-8 rounded-lg text-zinc-700 hover:text-zinc-900 hover:bg-zinc-900/[0.05] active:scale-95 flex items-center justify-center transition cursor-pointer shrink-0"
            title={isMuted ? 'Включить звук (M)' : 'Выключить звук (M)'}
          >
            {effectiveVolume === 0 ? (
              <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M11 5L6 9H2v6h4l5 4V5z" />
                <line x1="23" y1="9" x2="17" y2="15" />
                <line x1="17" y1="9" x2="23" y2="15" />
              </svg>
            ) : effectiveVolume < 0.5 ? (
              <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M11 5L6 9H2v6h4l5 4V5z" />
                <path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
              </svg>
            ) : (
              <svg className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M11 5L6 9H2v6h4l5 4V5z" />
                <path d="M15.54 8.46a5 5 0 0 1 0 7.07" />
                <path d="M19.07 4.93a10 10 0 0 1 0 14.14" />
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
            className="hidden sm:block w-20 h-1 rounded-full appearance-none cursor-pointer accent-zinc-700 bg-zinc-900/10"
          />

          <span className="hidden sm:inline font-mono text-xs tabular-nums text-zinc-400 w-9 text-right">
            {Math.round(effectiveVolume * 100)}%
          </span>
        </div>

      </div>
    </div >
  );
}
