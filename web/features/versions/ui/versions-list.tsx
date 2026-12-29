"use client";

import { Download, Lock } from "lucide-react";
import type { Version } from "../api/contracts";
import { formatDuration, formatFileSize } from "@/features/rooms/model/format";
import { VERSION_STATUS_CONFIG } from "../model/version-status";

type Props = {
    versions: Version[];
    onSelectVersion?: (version: Version) => void;
};

export function VersionsList({ versions, onSelectVersion }: Props) {
    return (
        <div className="overflow-hidden rounded-2xl border border-line bg-panel/70">
            <div className="divide-y divide-line">
                {versions.map((v) => {
                    const status = VERSION_STATUS_CONFIG[v.processing_status];
                    const isFrozen = v.access_status === "frozen";

                    return (
                        <div
                            key={v.id}
                            onClick={() => onSelectVersion?.(v)}
                            className={`flex flex-col gap-2.5 px-4 py-3.5 transition-colors sm:px-5 sm:py-4 ${onSelectVersion
                                ? "cursor-pointer hover:bg-panel-active/60 active:bg-panel-active"
                                : "hover:bg-panel-active/30"
                                } ${isFrozen ? "opacity-60" : ""}`}
                        >
                            {/* Верхний ряд: плашка v1 + название + статус */}
                            <div className="flex items-center justify-between gap-3">
                                <div className="flex min-w-0 items-center gap-3">
                                    <span className="inline-flex h-7 min-w-8 shrink-0 items-center justify-center rounded-lg bg-bg px-2 font-sans text-[12px] font-bold tabular-nums text-decorative-accent">
                                        v{v.version_number}
                                    </span>
                                    <p className="truncate font-sans text-[14px] font-bold text-ink sm:text-[15px]">
                                        {v.display_name}
                                    </p>
                                </div>

                                <span
                                    className={`inline-flex shrink-0 items-center rounded-full px-3 py-1 font-sans text-[12px] font-semibold ${status.badgeClass}`}
                                >
                                    {status.label}
                                </span>
                            </div>

                            {/* Нижний ряд: метрики слева, статус скачивания с иконкой справа */}
                            <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1 pl-11 font-sans text-[12px] tabular-nums">
                                <div className="flex items-center gap-4 text-faint">
                                    <span className="font-medium text-ink">
                                        {v.duration_ms !== null
                                            ? formatDuration(v.duration_ms)
                                            : "—"}
                                    </span>
                                    <span>{formatFileSize(v.file_size_bytes)}</span>
                                    {v.lufs !== null && (
                                        <span>{v.lufs.toFixed(1)} LUFS</span>
                                    )}
                                </div>

                                <span
                                    className={`inline-flex items-center gap-1.5 ${v.allow_download
                                        ? "font-semibold text-ink"
                                        : "text-faint"
                                        }`}
                                >
                                    {v.allow_download ? (
                                        <>
                                            <Download className="size-3.5 text-decorative-accent" />
                                            <span>Скачивание разрешено</span>
                                        </>
                                    ) : (
                                        <>
                                            <Lock className="size-3 text-faint/80" />
                                            <span>Скачивание запрещено</span>
                                        </>
                                    )}
                                </span>
                            </div>
                        </div>
                    );
                })}
            </div>
        </div>
    );
}

