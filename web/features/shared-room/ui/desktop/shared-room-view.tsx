"use client";

import { useMemo, useState } from "react";
import Link from "next/link";
import { ArrowLeft, ArrowUpDown } from "lucide-react";
import { routes } from "@/shared/config/routes";
import { formatDuration } from "@/features/rooms/model/format";
import type { Version } from "@/features/rooms/api/contracts";
import type { Comment, CommentStatus, ViewRoomResponse } from "../../api/contracts";
import type { WaveformData, WaveformMarker } from "@/features/player/api/contracts";
import { PlayerDockDesktop } from "@/features/player/ui/desktop/player-dock";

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

const STATUS_META: Record<CommentStatus, { label: string; badgeClass: string }> = {
    open: {
        label: "Открыт",
        badgeClass: "bg-status-open-bg text-status-open-ink",
    },
    in_progress: {
        label: "В работе",
        badgeClass: "bg-status-progress-bg text-status-progress-ink",
    },
    resolved: {
        label: "Исправлено",
        badgeClass: "bg-status-resolved-bg text-status-resolved-ink",
    },
    on_hold: {
        label: "На паузе",
        badgeClass: "bg-panel text-faint",
    },
    rejected: {
        label: "Отклонён",
        badgeClass: "bg-status-rejected-bg text-status-rejected-ink",
    },
};

export function DesktopSharedRoom({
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
    const [sortBy, setSortBy] = useState<"time" | "newest">("time");

    const rootComments = useMemo(() => {
        const roots = versionComments.filter((c) => c.parent_id === null);
        if (sortBy === "newest") {
            return [...roots].sort((a, b) => b.created_at.localeCompare(a.created_at));
        }
        return [...roots].sort((a, b) => a.timestamp_ms - b.timestamp_ms);
    }, [versionComments, sortBy]);

    const repliesByParent = useMemo(() => {
        const map = new Map<string, Comment[]>();
        for (const c of versionComments) {
            if (!c.parent_id) continue;
            const list = map.get(c.parent_id) ?? [];
            list.push(c);
            map.set(c.parent_id, list);
        }
        return map;
    }, [versionComments]);

    return (
        <div className="flex min-h-dvh w-full flex-col justify-between bg-bg text-ink">
            <div className="flex w-full flex-1 flex-col gap-6 px-8 pt-6 pb-8">
                {/* Верхняя полоса: хлебные крошки слева + переключатель версий справа */}
                <div className="flex items-center justify-between gap-4">
                    <div className="flex items-center gap-2 text-[13px]">
                        {isAuthenticated ? (
                            <Link
                                href={routes.rooms()}
                                className="inline-flex items-center gap-1.5 font-medium text-decorative-accent transition-colors hover:text-ink"
                            >
                                <ArrowLeft className="size-3.5" />
                                <span>Проекты</span>
                            </Link>
                        ) : (
                            <span className="font-display font-bold text-ink">
                                AudioApprove
                            </span>
                        )}
                        <span className="text-line">/</span>
                        <span className="text-faint">Аудиоревью</span>
                    </div>

                    <div className="flex items-center gap-1.5">
                        {readyVersions.map((v) => {
                            const isCurrent = v.id === activeVersion.id;
                            return (
                                <button
                                    key={v.id}
                                    type="button"
                                    onClick={() => onSelectVersion(v.id)}
                                    className={`h-8 cursor-pointer rounded-lg border px-2.5 font-sans text-[12px] font-bold tabular-nums transition-colors ${isCurrent
                                        ? "border-ink bg-panel text-ink"
                                        : "border-line bg-bg text-faint hover:text-ink"
                                        }`}
                                >
                                    V.{String(v.version_number).padStart(2, "0")}
                                </button>
                            );
                        })}
                    </div>
                </div>

                {/* Двухколоночная сетка: слева трек, справа комментарии */}
                <div className="grid grid-cols-[260px_1fr] items-start gap-10 pt-2">
                    <aside className="flex flex-col gap-5">
                        <div>
                            <p className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative">
                                {activeVersion.display_name}
                            </p>
                            <h1 className="mt-1.5 font-display text-[32px] font-bold leading-[1.1] tracking-tight text-ink">
                                {room.title}
                            </h1>
                        </div>

                        <div className="grid grid-cols-2 gap-4 border-t border-line pt-4">
                            <div>
                                <p className="text-[11px] font-medium text-faint">
                                    Длительность
                                </p>
                                <p className="mt-1 font-sans text-[14px] font-bold tabular-nums text-ink">
                                    {activeVersion.duration_ms
                                        ? formatDuration(activeVersion.duration_ms)
                                        : "—"}
                                </p>
                            </div>
                            <div>
                                <p className="text-[11px] font-medium text-faint">
                                    Громкость
                                </p>
                                <p className="mt-1 font-sans text-[14px] font-bold tabular-nums text-ink">
                                    {activeVersion.lufs !== null
                                        ? `${activeVersion.lufs.toFixed(1)} LUFS`
                                        : "—"}
                                </p>
                            </div>
                        </div>
                    </aside>
                    <section className="flex min-w-0 flex-col gap-4">
                        <div className="flex items-center justify-between gap-4">
                            <div className="flex items-center gap-2.5">
                                <h2 className="font-display text-[20px] font-bold tracking-tight text-ink">
                                    Комментарии
                                </h2>
                                <span className="inline-flex h-6 min-w-6 items-center justify-center rounded-md bg-panel px-2 font-sans text-[12px] font-bold tabular-nums text-decorative-accent">
                                    {versionComments.length}
                                </span>
                            </div>

                            <button
                                type="button"
                                onClick={() =>
                                    setSortBy((prev) =>
                                        prev === "time" ? "newest" : "time"
                                    )
                                }
                                className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-[12px] font-medium text-faint transition-colors hover:bg-panel hover:text-ink"
                            >
                                <ArrowUpDown className="size-3.5" />
                                <span>
                                    {sortBy === "time" ? "По таймкоду" : "Сначала новые"}
                                </span>
                            </button>
                        </div>

                        {rootComments.length === 0 ? (
                            <div className="rounded-2xl border border-dashed border-line bg-panel/40 px-6 py-12 text-center text-[13px] text-faint">
                                Пока нет комментариев. Выберите момент на волне ниже и оставьте первую заметку.
                            </div>
                        ) : (
                            <div className="flex flex-col gap-2">
                                {rootComments.map((c) => {
                                    const isSelected = c.id === activeCommentId;
                                    const authorName = c.guest_name || "Участник";
                                    const initial = authorName.charAt(0).toUpperCase();
                                    const status = STATUS_META[c.status];
                                    const replies = repliesByParent.get(c.id) ?? [];

                                    return (
                                        <div
                                            key={c.id}
                                            onClick={() =>
                                                onSelectComment(c.id, c.timestamp_ms)
                                            }
                                            className={`cursor-pointer rounded-2xl border px-4 py-3.5 transition-colors ${isSelected
                                                ? "border-play-bg/60 bg-panel-active"
                                                : "border-transparent bg-panel/45 hover:border-line hover:bg-panel/80"
                                                }`}
                                        >
                                            <div className="flex items-start gap-3">
                                                <span className="mt-0.5 shrink-0 rounded-md bg-bg px-2 py-0.5 font-sans text-[11px] font-bold tabular-nums text-decorative-accent">
                                                    {formatDuration(c.timestamp_ms)}
                                                </span>

                                                <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-panel text-[12px] font-bold text-ink">
                                                    {initial}
                                                </span>

                                                <div className="min-w-0 flex-1">
                                                    <div className="flex items-center gap-2">
                                                        <span className="text-[13px] font-bold text-ink">
                                                            {authorName}
                                                        </span>
                                                        <span
                                                            className={`inline-flex items-center rounded-full px-2 py-0.5 text-[11px] font-semibold ${status.badgeClass}`}
                                                        >
                                                            {status.label}
                                                        </span>
                                                    </div>

                                                    <p className="mt-1 text-[13px] leading-relaxed text-ink">
                                                        {c.body}
                                                    </p>

                                                    {replies.length > 0 && (
                                                        <div className="mt-2.5 flex flex-col gap-2 border-l-2 border-line pl-3">
                                                            {replies.map((r) => {
                                                                const rName =
                                                                    r.guest_name ||
                                                                    "Участник";
                                                                return (
                                                                    <div
                                                                        key={r.id}
                                                                        className="text-[12px]"
                                                                    >
                                                                        <span className="font-bold text-ink">
                                                                            {rName}
                                                                        </span>
                                                                        <p className="mt-0.5 text-faint">
                                                                            {r.body}
                                                                        </p>
                                                                    </div>
                                                                );
                                                            })}
                                                        </div>
                                                    )}
                                                </div>
                                            </div>
                                        </div>
                                    );
                                })}
                            </div>
                        )}
                    </section>
                </div>
            </div>

            <PlayerDockDesktop
                waveform={waveform}
                markers={markers}
                isSubmittingComment={isSubmittingComment}
                onMarkerClick={(m) => onSelectComment(m.id, m.timestampMs)}
                onSubmitComment={onSubmitComment}
            />
        </div>
    );
}
