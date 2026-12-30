"use client";

import { useState, type FormEvent } from "react";
import { usePlayerStore } from "./player-store";

export function formatTimeSec(sec: number): string {
    if (!Number.isFinite(sec) || sec <= 0) return "00:00";
    const total = Math.floor(sec);
    const m = Math.floor(total / 60);
    const s = total % 60;
    return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export function usePlayerDockForm(params: {
    isSubmittingComment: boolean;
    onSubmitComment: (payload: {
        timestampMs: number;
        body: string;
    }) => Promise<void>;
}) {
    const { isSubmittingComment, onSubmitComment } = params;

    const isPlaying = usePlayerStore((s) => s.isPlaying);
    const currentTime = usePlayerStore((s) => s.currentTime);
    const pinnedTimeMs = usePlayerStore((s) => s.pinnedTimeMs);
    const pause = usePlayerStore((s) => s.pause);
    const pinTime = usePlayerStore((s) => s.pinTime);
    const unpinTime = usePlayerStore((s) => s.unpinTime);

    const [body, setBody] = useState("");

    const activeTimestampMs =
        pinnedTimeMs !== null ? pinnedTimeMs : Math.round(currentTime * 1000);

    const handleFocusInput = () => {
        if (pinnedTimeMs === null) {
            pinTime();
        }
        if (isPlaying) {
            pause();
        }
    };

    const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const trimmedBody = body.trim();
        if (!trimmedBody || isSubmittingComment) return;

        await onSubmitComment({
            timestampMs: activeTimestampMs,
            body: trimmedBody,
        });

        setBody("");
        unpinTime();
    };

    return {
        body,
        setBody,
        activeTimestampMs,
        handleFocusInput,
        pinCurrentTime: () => pinTime(),
        handleSubmit,
    };
}
