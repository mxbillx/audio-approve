"use client";

import { ArrowUp, Loader2, Pause, Play } from "lucide-react";
import type { WaveformData, WaveformMarker } from "../../api/contracts";
import { usePlayerStore } from "../../model/player-store";
import { formatTimeSec, usePlayerDockForm } from "../../model/use-player-dock-form";
import { Waveform } from "../waveform";

type Props = {
    waveform?: WaveformData;
    markers?: WaveformMarker[];
    isAuthenticated: boolean;
    isSubmittingComment?: boolean;
    onMarkerClick?: (marker: WaveformMarker) => void;
    onSubmitComment: (payload: {
        timestampMs: number;
        body: string;
        guestName?: string;
    }) => Promise<void>;
};

export function PlayerDockMobile({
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
        <div className="sticky bottom-0 z-30 -mx-[calc(50vw-50%)] w-screen rounded-t-[28px] border-t border-player-stroke bg-player pt-4 pb-[calc(1.125rem+env(safe-area-inset-bottom))] text-player-text shadow-2xl">
            <div className="flex w-full flex-col gap-3.5">
                {/* 1. Волна от края до края экрана */}
                <Waveform
                    waveform={waveform}
                    currentTime={currentTime}
                    duration={duration}
                    markers={markers}
                    onSeek={(sec) => {
                        seek(sec);
                    }}
                    onMarkerClick={onMarkerClick}
                />

                <div className="flex flex-col gap-3.5 px-5">
                    {error && (
                        <p className="text-center text-[12px] font-medium text-status-rejected-ink">
                            {error}
                        </p>
                    )}

                    {/* 2. Светлый Play по центру, время слева, 1× справа */}
                    <div className="flex items-center justify-between gap-4">
                        <div className="font-sans text-[13px] font-semibold tabular-nums">
                            <span className="text-player-text">
                                {formatTimeSec(currentTime)}
                            </span>
                            <span className="mx-1 text-player-muted">/</span>
                            <span className="text-player-muted">
                                {formatTimeSec(duration)}
                            </span>
                        </div>

                        <button
                            type="button"
                            onClick={togglePlay}
                            aria-label={isPlaying ? "Пауза" : "Воспроизвести"}
                            className="flex size-12 cursor-pointer items-center justify-center rounded-full bg-player-text text-player shadow-md transition-transform active:scale-95"
                        >
                            {isBuffering ? (
                                <Loader2 className="size-5 animate-spin" />
                            ) : isPlaying ? (
                                <Pause className="size-5 fill-current" />
                            ) : (
                                <Play className="ml-0.5 size-5 fill-current" />
                            )}
                        </button>

                        <button
                            type="button"
                            onClick={cycleRate}
                            aria-label="Скорость воспроизведения"
                            className="flex h-9 min-w-12 cursor-pointer items-center justify-center rounded-xl bg-player-input px-3 font-sans text-[13px] font-bold tabular-nums text-player-text transition-opacity active:opacity-80"
                        >
                            {playbackRate}×
                        </button>
                    </div>

                    {/* 3. Инпут комментария */}
                    <form
                        onSubmit={handleSubmit}
                        className="flex items-center gap-2 rounded-2xl border border-player-stroke bg-player-input p-1.5 pl-2.5 focus-within:border-play-bg/70"
                    >
                        <button
                            type="button"
                            onClick={pinCurrentTime}
                            title="Обновить таймкод на текущую секунду"
                            className="shrink-0 rounded-lg bg-player-badge px-2.5 py-1 font-sans text-[12px] font-bold tabular-nums text-play-bg"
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
                            aria-label="Отправить комментарий"
                            className="flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-xl bg-play-bg text-play-ink transition-opacity disabled:opacity-40"
                        >
                            <ArrowUp className="size-4 stroke-[2.5]" />
                        </button>
                    </form>
                </div>
            </div>
        </div>
    );
}
