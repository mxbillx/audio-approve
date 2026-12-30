"use client";

import Link from "next/link";
import { ArrowLeft } from "lucide-react";
import { routes } from "@/shared/config/routes";
import { formatDuration } from "@/features/rooms/model/format";
import type { Version } from "@/features/rooms/api/contracts";
import type { Comment, ViewRoomResponse } from "../../api/contracts";
import type { WaveformData, WaveformMarker } from "@/features/player/api/contracts";
import { PlayerDockMobile } from "@/features/player/ui/mobile/player-dock";

type Props = {
    room: ViewRoomResponse;
    readyVersions: Version[];
    activeVersion: Version;
    versionComments: Comment[];
    waveform?: WaveformData;
    markers: WaveformMarker[];
    activeCommentId: string | null;
    isAuthenticated: boolean;
    isSubmittingComment: boolean;
    onSelectVersion: (id: string) => void;
    onSelectComment: (commentId: string, timestampMs: number) => void;
    onSubmitComment: (payload: {
        timestampMs: number;
        body: string;
        guestName?: string;
        parentId?: string | null;
    }) => Promise<void>;
};

export function MobileSharedRoom({
    room,
    readyVersions,
    activeVersion,
    versionComments,
    waveform,
    markers,
    activeCommentId,
    isAuthenticated,
    isSubmittingComment,
    onSelectVersion,
    onSelectComment,
    onSubmitComment,
}: Props) {
    return (
        <div className="flex min-h-dvh w-full flex-col justify-between bg-bg text-ink">
            <div className="mx-auto flex w-full max-w-lg flex-1 flex-col gap-5 px-5 pt-4 pb-6">
                <div className="flex items-center justify-between gap-3">
                    {isAuthenticated ? (
                        <Link
                            href={routes.rooms()}
                            className="inline-flex items-center gap-1.5 text-[13px] font-medium text-decorative-accent active:opacity-75"
                        >
                            <ArrowLeft className="size-4" />
                            <span>Проекты</span>
                        </Link>
                    ) : (
                        <span className="font-display text-[14px] font-bold text-ink">
                            AudioApprove
                        </span>
                    )}

                    <div className="flex items-center gap-1.5">
                        {readyVersions.map((v) => {
                            const isCurrent = v.id === activeVersion.id;
                            return (
                                <button
                                    key={v.id}
                                    type="button"
                                    onClick={() => onSelectVersion(v.id)}
                                    className={`h-8 rounded-lg border px-2.5 font-sans text-[12px] font-bold tabular-nums transition-colors ${isCurrent
                                        ? "border-ink bg-panel text-ink"
                                        : "border-line bg-bg text-faint"
                                        }`}
                                >
                                    V.{String(v.version_number).padStart(2, "0")}
                                </button>
                            );
                        })}
                    </div>
                </div>
                <div>
                    <p className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative">
                        Аудиоревью
                    </p>
                    <h1 className="mt-1 font-display text-[26px] font-bold leading-tight tracking-tight text-ink">
                        {room.title}
                    </h1>
                    <p className="mt-1 font-sans text-[13px] tabular-nums text-faint">
                        {activeVersion.display_name} ·{" "}
                        {activeVersion.duration_ms
                            ? formatDuration(activeVersion.duration_ms)
                            : "—"}
                    </p>
                </div>

                <section className="flex flex-col gap-3">
                    <div className="flex items-center gap-2">
                        <h2 className="font-display text-[18px] font-bold text-ink">
                            Комментарии
                        </h2>
                        <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-md bg-panel px-1.5 font-sans text-[11px] font-bold tabular-nums text-decorative-accent">
                            {versionComments.length}
                        </span>
                    </div>

                    {versionComments.length === 0 ? (
                        <div className="rounded-2xl border border-dashed border-line bg-panel/40 px-4 py-8 text-center text-[13px] text-faint">
                            Пока нет комментариев. Выберите момент на волне ниже и оставьте первую заметку.
                        </div>
                    ) : (
                        <div className="flex flex-col gap-2">
                            {versionComments.map((c) => {
                                const isSelected = c.id === activeCommentId;
                                return (
                                    <div
                                        key={c.id}
                                        onClick={() =>
                                            onSelectComment(c.id, c.timestamp_ms)
                                        }
                                        className={`rounded-2xl border p-3.5 transition-colors ${isSelected
                                            ? "border-ink bg-panel-active"
                                            : "border-line bg-panel/60"
                                            }`}
                                    >
                                        <div className="flex items-center justify-between gap-2">
                                            <span className="text-[13px] font-bold text-ink">
                                                {c.guest_name || "Участник"}
                                            </span>
                                            <span className="rounded-md bg-bg px-2 py-0.5 font-sans text-[11px] font-bold tabular-nums text-decorative-accent">
                                                {formatDuration(c.timestamp_ms)}
                                            </span>
                                        </div>
                                        <p className="mt-1.5 text-[13px] leading-relaxed text-ink">
                                            {c.body}
                                        </p>
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </section>
            </div>

            <PlayerDockMobile
                waveform={waveform}
                markers={markers}
                isAuthenticated={isAuthenticated}
                isSubmittingComment={isSubmittingComment}
                onMarkerClick={(m) => onSelectComment(m.id, m.timestampMs)}
                onSubmitComment={onSubmitComment}
            />
        </div>
    );
}
