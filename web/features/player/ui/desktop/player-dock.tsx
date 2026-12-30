"use client";

import { ArrowUp, Loader2, Pause, Play } from "lucide-react";
import type { WaveformData, WaveformMarker } from "../../api/contracts";
import { usePlayerStore } from "../../model/player-store";
import { formatTimeSec, usePlayerDockForm } from "../../model/use-player-dock-form";
import { Waveform } from "../waveform";

type Props = {
    waveform?: WaveformData;
    markers?: WaveformMarker[];
    isSubmittingComment?: boolean;
    onMarkerClick?: (marker: WaveformMarker) => void;
    onSubmitComment: (payload: {
        timestampMs: number;
        body: string;
    }) => Promise<void>;
};

export function PlayerDockDesktop({
    waveform,
    markers = [],
    isSubmittingComment = false,
    onMarkerClick,
    onSubmitComment,
}: Props) {
    const isPlaying = usePlayerStore((s) => s.isPlaying);
    const isBuffering = usePlayerStore((s) => s.isBuffering);
    const currentTime = usePlayerStore((s) => s.currentTime);
    const duration = usePlayerStore((s) => s.duration);
    const playbackRate = usePlayerStore((s) => s.playbackRate);
    const error = usePlayerStore((s) => s.error);

    const togglePlay = usePlayerStore((s) => s.togglePlay);
    const seek = usePlayerStore((s) => s.seek);
    const cycleRate = usePlayerStore((s) => s.cycleRate);

    const {
        body,
        setBody,
        activeTimestampMs,
        handleFocusInput,
        pinCurrentTime,
        handleSubmit,
    } = usePlayerDockForm({
        isSubmittingComment,
        onSubmitComment,
    });

    return (
        <div className="sticky bottom-0 z-30 w-full border-t border-player-stroke bg-player pt-3.5 pb-5 text-player-text shadow-2xl">
            <div className="flex w-full flex-col gap-3.5">
                {/* 1. Волна на 100% ширины экрана со шкалой времени */}
                <Waveform
                    waveform={waveform}
                    currentTime={currentTime}
                    duration={duration}
                    markers={markers}
                    showTimeAxis
                    onSeek={(sec) => seek(sec)}
                    onMarkerClick={onMarkerClick}
                />

                {/* 2. Панель управления и инпут на 100% ширины экрана (без max-w) */}
                <div className="flex w-full flex-col gap-3.5 px-8">
                    {error && (
                        <p className="text-[12px] font-medium text-status-rejected-ink">
                            {error}
                        </p>
                    )}

                    <div className="flex items-center justify-between gap-4">
                        {/* Слева: светлый круглый Play + таймер */}
                        <div className="flex items-center gap-3.5">
                            <button
                                type="button"
                                onClick={togglePlay}
                                aria-label={isPlaying ? "Пауза" : "Воспроизвести"}
                                className="flex size-10 cursor-pointer items-center justify-center rounded-full bg-player-text text-player shadow-sm transition-transform hover:scale-105 active:scale-95"
                            >
                                {isBuffering ? (
                                    <Loader2 className="size-4 animate-spin" />
                                ) : isPlaying ? (
                                    <Pause className="size-4 fill-current" />
                                ) : (
                                    <Play className="ml-0.5 size-4 fill-current" />
                                )}
                            </button>

                            <div className="font-sans text-[13px] font-semibold tabular-nums">
                                <span className="text-player-text">
                                    {formatTimeSec(currentTime)}
                                </span>
                                <span className="mx-1 text-player-muted">/</span>
                                <span className="text-player-muted">
                                    {formatTimeSec(duration)}
                                </span>
                            </div>
                        </div>

                        {/* Справа: скорость 1× */}
                        <button
                            type="button"
                            onClick={cycleRate}
                            aria-label="Скорость воспроизведения"
                            className="flex h-8 min-w-11 cursor-pointer items-center justify-center rounded-lg bg-player-input px-2.5 font-sans text-[12px] font-bold tabular-nums text-player-text transition-opacity hover:opacity-85"
                        >
                            {playbackRate}×
                        </button>
                    </div>

                    {/* 3. Полноширинный инпут комментария */}
                    <form
                        onSubmit={handleSubmit}
                        className="flex w-full items-center gap-3 rounded-2xl border border-player-stroke bg-player-input p-1.5 pl-3 focus-within:border-play-bg/70"
                    >
                        <button
                            type="button"
                            onClick={pinCurrentTime}
                            title="Обновить таймкод на текущую секунду"
                            className="shrink-0 rounded-lg bg-player-badge px-2.5 py-1 font-sans text-[12px] font-bold tabular-nums text-play-bg transition-opacity hover:opacity-85"
                        >
                            {formatTimeSec(activeTimestampMs / 1000)}
                        </button>

                        <input
                            type="text"
                            value={body}
                            onFocus={handleFocusInput}
                            onChange={(e) => setBody(e.target.value)}
                            placeholder="Написать комментарий..."
                            autoComplete="off"
                            disabled={isSubmittingComment}
                            className="min-w-0 flex-1 bg-transparent text-[13px] text-player-text placeholder:text-player-muted focus:outline-none"
                        />

                        <button
                            type="submit"
                            disabled={!body.trim() || isSubmittingComment}
                            className="inline-flex h-9 shrink-0 cursor-pointer items-center gap-1.5 rounded-full bg-play-bg px-4 font-sans text-[13px] font-bold text-play-ink transition-opacity disabled:opacity-40"
                        >
                            <span>Отправить</span>
                            <ArrowUp className="size-3.5 stroke-[2.5]" />
                        </button>
                    </form>
                </div>
            </div>
        </div>
    );
}
