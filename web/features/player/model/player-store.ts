"use client";

import { create } from "zustand";
import { audioEngine } from "./audio-engine";

export const PLAYBACK_RATES = [1, 1.25, 1.5] as const;
export type PlaybackRate = (typeof PLAYBACK_RATES)[number];

interface PlayerStore {
    isPlaying: boolean;
    isBuffering: boolean;
    currentTime: number; // секунды
    duration: number;    // секунды
    playbackRate: PlaybackRate;
    pinnedTimeMs: number | null;
    error: string | null;

    loadVersion: (params: {
        streamUrl: string;
        bearerToken?: string | null;
        durationSec?: number;
        preserveTime?: boolean;
        autoPlay?: boolean;
    }) => void;
    togglePlay: () => void;
    play: () => void;
    pause: () => void;
    seek: (timeSec: number) => void;
    cycleRate: () => void;
    pinTime: (ms?: number) => void;
    unpinTime: () => void;
    reset: () => void;
}

export const usePlayerStore = create<PlayerStore>((set, get) => {
    audioEngine.setCallbacks({
        onTick: (positionSec) => set({ currentTime: positionSec }),
        onDuration: (durationSec) => {
            if (durationSec > 0) set({ duration: durationSec });
        },
        // Как только трек поехал — снимаем заморозку таймкода комментария
        onPlayStateChange: (isPlaying) =>
            set((s) => ({
                isPlaying,
                pinnedTimeMs: isPlaying ? null : s.pinnedTimeMs,
            })),
        onBufferingChange: (isBuffering) => set({ isBuffering }),
        onError: (message) => set({ error: message, isPlaying: false }),
        onEnded: () => set({ isPlaying: false }),
    });

    return {
        isPlaying: false,
        isBuffering: false,
        currentTime: 0,
        duration: 0,
        playbackRate: 1,
        pinnedTimeMs: null,
        error: null,

        loadVersion: ({
            streamUrl,
            bearerToken,
            durationSec = 0,
            preserveTime = false,
            autoPlay,
        }) => {
            const prev = get();
            const nextOffset = preserveTime
                ? Math.min(prev.currentTime, durationSec || prev.currentTime)
                : 0;
            const shouldAutoPlay = autoPlay ?? prev.isPlaying;

            set({
                error: null,
                currentTime: nextOffset,
                pinnedTimeMs: null,
                ...(durationSec > 0 ? { duration: durationSec } : {}),
            });

            audioEngine.load(streamUrl, nextOffset, shouldAutoPlay, bearerToken);
        },

        togglePlay: () => audioEngine.togglePlay(),
        play: () => void audioEngine.play(),
        pause: () => audioEngine.pause(),

        seek: (timeSec) => {
            audioEngine.seek(timeSec);
            set((s) =>
                s.pinnedTimeMs !== null
                    ? { pinnedTimeMs: Math.round(timeSec * 1000) }
                    : {}
            );
        },

        cycleRate: () => {
            const current = get().playbackRate;
            const nextIndex = (PLAYBACK_RATES.indexOf(current) + 1) % PLAYBACK_RATES.length;
            const nextRate = PLAYBACK_RATES[nextIndex];
            audioEngine.setRate(nextRate);
            set({ playbackRate: nextRate });
        },

        pinTime: (ms) => {
            const targetMs = ms ?? Math.round(get().currentTime * 1000);
            set({ pinnedTimeMs: targetMs });
        },

        unpinTime: () => set({ pinnedTimeMs: null }),

        reset: () => {
            audioEngine.dispose();
            set({
                isPlaying: false,
                isBuffering: false,
                currentTime: 0,
                duration: 0,
                pinnedTimeMs: null,
                error: null,
            });
        },
    };
});
