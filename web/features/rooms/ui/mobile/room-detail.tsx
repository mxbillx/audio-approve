"use client";

import Link from "next/link";
import { useState } from "react";
import {
    ArrowLeft,
    ArrowUpRight,
    Check,
    Copy,
    Lock,
    Play,
    Settings,
    Upload,
} from "lucide-react";
import { Button } from "@/shared/components/mobile/button";
import { AudioEmptyIconMobile } from "@/shared/components/mobile/audio-empty-icon";
import { UploadVersionSheet } from "@/shared/components/mobile/upload-version-sheet";
import { buildAbsoluteUrl, routes } from "@/shared/config/routes";
import type { RoomDetail as RoomDetailType } from "../../api/contracts";
import {
    ROOM_ACCESS_LABELS,
} from "../../model/format";
import { VersionsList } from "@/features/versions/ui/versions-list";
import { THEMES_META } from "@/shared/config/themes";

type Props = {
    room: RoomDetailType | null;
    isLoading: boolean;
    onBack: () => void;
};

export function RoomDetail({ room, isLoading, onBack }: Props) {
    const [copied, setCopied] = useState(false);
    const [uploadOpen, setUploadOpen] = useState(false);

    const handleCopySlug = () => {
        if (!room) return;
        void navigator.clipboard.writeText(
            buildAbsoluteUrl(routes.roomShare(room.share_slug))
        );
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    if (isLoading || !room) {
        return (
            <div className="flex flex-col gap-4">
                <button
                    type="button"
                    onClick={onBack}
                    className="-ml-2 inline-flex min-h-10 w-fit items-center gap-1.5 px-2 text-[13px] font-medium text-decorative-accent active:opacity-75"
                >
                    <ArrowLeft className="size-4" />
                    <span>Проекты</span>
                </button>
                <div className="rounded-2xl border border-line bg-panel/60 px-4 py-12 text-center text-[13px] text-faint">
                    Загружаем проект...
                </div>
            </div>
        );
    }

    const sortedVersions = [...room.versions].sort(
        (a, b) => b.version_number - a.version_number
    );
    const isFrozen = room.access_status === "frozen";

    return (
        <div className="flex flex-col gap-6">
            {/* Хлебные крошки */}
            <div className="flex items-center gap-2 text-[13px]">
                <button
                    type="button"
                    onClick={onBack}
                    className="-ml-2 inline-flex min-h-9 items-center gap-1.5 px-2 font-medium text-decorative-accent transition-opacity active:opacity-75"
                >
                    <ArrowLeft className="size-4" />
                    <span>Проекты</span>
                </button>
                <span className="text-line">/</span>
                <span className="truncate text-faint">Управление проектом</span>
            </div>

            {/* Заголовок и блок кнопок действий */}
            <div className="flex flex-col gap-4">
                <div>
                    <p className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative">
                        Проект
                    </p>
                    <h1 className="mt-1 font-display text-[32px] font-bold leading-tight tracking-tight text-ink">
                        {room.title}
                    </h1>
                </div>

                <div className="flex flex-col gap-2.5">
                    <div className="grid grid-cols-2 gap-2.5">
                        <Link href={routes.roomEdit(room.id)} className="block">
                            <Button
                                variant="ghost"
                                size="md"
                                className="h-11 w-full border border-line bg-panel/75 px-3 text-[13px] font-semibold text-ink"
                            >
                                <Settings className="size-4 shrink-0 text-faint" />
                                <span className="truncate">Настройки</span>
                            </Button>
                        </Link>

                        <Button
                            variant="ghost"
                            size="md"
                            onClick={handleCopySlug}
                            className="h-11 w-full border border-line bg-panel/75 px-3 text-[13px] font-semibold text-ink"
                        >
                            {copied ? (
                                <Check className="size-4 shrink-0 text-status-resolved-ink" />
                            ) : (
                                <Copy className="size-4 shrink-0 text-faint" />
                            )}
                            <span className="truncate">
                                {copied ? "Скопировано" : "Ссылка"}
                            </span>
                        </Button>
                    </div>

                    <Link href={routes.roomShare(room.share_slug)} className="block">
                        <Button
                            variant="accent"
                            size="md"
                            className="h-12 w-full"
                        >
                            <Play className="size-4 fill-current" />
                            <span>Открыть плеер</span>
                        </Button>
                    </Link>
                </div>
            </div>

            {/* Карточка «Сведения о проекте» */}
            <section className="flex flex-col gap-4 rounded-2xl border border-line bg-panel/70 p-5">
                <h2 className="text-[16px] font-bold text-ink">Сведения о проекте</h2>

                <div className="grid grid-cols-2 gap-4">
                    <div>
                        <p className="text-[11px] font-medium text-faint">Доступ</p>
                        <p className="mt-1 flex items-center gap-1.5 text-[13px] font-semibold text-ink">
                            {room.access_mode === "password" && (
                                <Lock className="size-3.5 shrink-0 text-decorative-accent" />
                            )}
                            <span>{ROOM_ACCESS_LABELS[room.access_mode]}</span>
                        </p>
                    </div>
                    <div>
                        <p className="text-[11px] font-medium text-faint">Тариф</p>
                        <p className="mt-1 font-mono text-[13px] font-semibold uppercase text-ink">
                            {room.plan_tier}
                        </p>
                    </div>
                </div>

                <div className="border-t border-line pt-4">
                    <p className="text-[11px] font-medium text-faint">Оформление</p>
                    <div className="mt-1.5 flex items-center gap-2">
                        <span
                            aria-hidden="true"
                            className="size-3.5 rounded-full border border-black/15"
                            style={{
                                backgroundColor: THEMES_META[room.theme ?? "light"].accent,
                            }}
                        />
                        <span className="text-[13px] font-semibold text-ink">
                            {THEMES_META[room.theme ?? "light"].title}
                        </span>
                    </div>
                </div>


                <div className="border-t border-line pt-4">
                    <p className="text-[11px] font-medium text-faint">Публичная ссылка</p>
                    <Link
                        href={routes.roomShare(room.share_slug)}
                        className="mt-1.5 inline-flex max-w-full items-center gap-1 font-mono text-[13px] font-medium text-decorative-accent active:opacity-75"
                    >
                        <span className="truncate">/s/{room.share_slug}</span>
                        <ArrowUpRight className="size-3.5 shrink-0" />
                    </Link>
                </div>
            </section>

            {/* Секция «Версии */}
            <section className="flex flex-col gap-3.5">
                <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-2.5">
                        <h2 className="font-display text-[20px] font-bold tracking-tight text-ink">
                            Версии
                        </h2>
                        <span className="inline-flex h-6 min-w-6 items-center justify-center rounded-full bg-panel px-2 font-mono text-[12px] font-semibold text-decorative-accent">
                            {sortedVersions.length}
                        </span>
                    </div>

                    {sortedVersions.length > 0 && (
                        <Button
                            variant="accent"
                            size="sm"
                            onClick={() => setUploadOpen(true)}
                            disabled={isFrozen}
                        >
                            <Upload className="size-3.5" />
                            <span>Загрузить</span>
                        </Button>
                    )}
                </div>

                {sortedVersions.length === 0 ? (
                    <div className="flex flex-col items-center gap-4 rounded-2xl border border-dashed border-line bg-panel/40 px-5 py-9 text-center">
                        <AudioEmptyIconMobile className="h-auto w-[184px]" />
                        <div>
                            <p className="text-[15px] font-bold text-ink">
                                В комнате пока нет версий трека
                            </p>
                            <p className="mt-1.5 max-w-[270px] text-[13px] leading-relaxed text-faint">
                                Загрузите WAV или MP3. Сервис построит звуковую волну и включит комментарии по таймкоду.
                            </p>
                        </div>

                        <Button
                            variant="ghost"
                            size="md"
                            onClick={() => setUploadOpen(true)}
                            disabled={isFrozen}
                            className="mt-1 h-10 border border-line bg-panel/80 px-4 text-[13px] font-semibold text-ink"
                        >
                            <Upload className="size-4 text-faint" />
                            <span>Загрузить версию</span>
                        </Button>
                    </div>
                ) : (
                    <VersionsList versions={sortedVersions} />
                )}
            </section>

            {/* Шит загрузки новой версии */}
            <UploadVersionSheet
                roomId={room.id}
                open={uploadOpen}
                onClose={() => setUploadOpen(false)}
            />
        </div>
    );
}
