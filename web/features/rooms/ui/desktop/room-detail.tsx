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
import { Button } from "@/shared/components/desktop/button";
import { AudioEmptyIconDesktop } from "@/shared/components/desktop/audio-empty-icon";
import { UploadVersionModal } from "@/shared/components/desktop/upload-version-modal";
import { buildAbsoluteUrl, routes } from "@/shared/config/routes";
import { appTextDesktop } from "@/shared/styles/typography";
import type { RoomDetail as RoomDetailType } from "../../api/contracts";
import { ROOM_ACCESS_LABELS } from "../../model/format";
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
            <div className="flex flex-col gap-5">
                <button
                    type="button"
                    onClick={onBack}
                    className={`inline-flex w-fit cursor-pointer items-center gap-1.5 hover:text-ink ${appTextDesktop.navLink}`}
                >
                    <ArrowLeft className="size-3.5" />
                    <span>Проекты</span>
                </button>
                <div className="rounded-2xl border border-line bg-panel/50 px-6 py-14 text-center text-[13px] text-faint">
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
        <div className="flex flex-col gap-8">
            {/* Верхняя шапка: хлебные крошки, название проекта и кнопки действий */}
            <header className="flex flex-col gap-3">
                <div className="flex items-center gap-2">
                    <button
                        type="button"
                        onClick={onBack}
                        className={`inline-flex cursor-pointer items-center gap-1.5 transition-colors hover:text-ink ${appTextDesktop.navLink}`}
                    >
                        <ArrowLeft className="size-3.5" />
                        <span>Проекты</span>
                    </button>
                    <span className="text-line">/</span>
                    <span className={appTextDesktop.eyebrow}>Управление проектом</span>
                </div>

                <div className="flex items-end justify-between gap-6">
                    <div className="min-w-0">
                        <p className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative">
                            Проект
                        </p>
                        <h1 className="mt-1 truncate font-display text-[32px] font-bold leading-tight tracking-tight text-ink">
                            {room.title}
                        </h1>
                    </div>

                    <div className="flex shrink-0 items-center gap-2">
                        <Button
                            variant="ghost"
                            size="sm"
                            onClick={handleCopySlug}
                            className="border border-line bg-panel/60"
                        >
                            {copied ? (
                                <Check className="size-3.5 text-status-resolved-ink" />
                            ) : (
                                <Copy className="size-3.5 text-faint" />
                            )}
                            <span>{copied ? "Скопировано" : "Ссылка"}</span>
                        </Button>
                        <Link href={routes.roomEdit(room.id)}>
                            <Button
                                variant="ghost"
                                size="sm"
                                className="border border-line bg-panel/60"
                            >
                                <Settings className="size-3.5 text-faint" />
                                <span>Настройки</span>
                            </Button>
                        </Link>
                    </div>
                </div>
            </header>

            {/* Двухколоночная сетка: слева сведения, справа версии */}
            <div className="grid grid-cols-[260px_1fr] items-start gap-8">
                {/* Левая колонка: Сведения о проекте */}
                {/* Левая колонка: Сведения о проекте */}
                <aside className="flex flex-col gap-4 rounded-2xl border border-line bg-panel/60 p-5">
                    <h2 className="text-[14px] font-bold text-ink">Сведения о проекте</h2>

                    <div className="grid grid-cols-2 gap-3 border-t border-line pt-3.5">
                        <div>
                            <p className="text-[11px] font-medium text-faint">Доступ</p>
                            <p className="mt-0.5 flex items-center gap-1.5 text-[13px] font-semibold text-ink">
                                {room.access_mode === "password" && (
                                    <Lock className="size-3.5 shrink-0 text-decorative-accent" />
                                )}
                                <span>{ROOM_ACCESS_LABELS[room.access_mode]}</span>
                            </p>
                        </div>
                        <div>
                            <p className="text-[11px] font-medium text-faint">Тариф</p>
                            <p className="mt-0.5 font-sans text-[13px] font-semibold uppercase text-ink">
                                {room.plan_tier}
                            </p>
                        </div>
                    </div>

                    <div className="border-t border-line pt-3.5">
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


                    <div className="border-t border-line pt-3.5">
                        <p className="text-[11px] font-medium text-faint">Публичная ссылка</p>
                        <a
                            href={routes.roomShare(room.share_slug)}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="group mt-1.5 flex w-full items-center gap-1 font-sans text-[12px] font-medium text-decorative-accent transition-colors hover:text-ink"
                        >
                            <span className="truncate">/s/{room.share_slug}</span>
                            <ArrowUpRight className="size-3.5 shrink-0 opacity-75 transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:opacity-100" />
                        </a>
                    </div>
                </aside>

                {/* Правая колонка: версии */}
                <section className="flex min-w-0 flex-col gap-4">
                    <div className="flex items-center justify-between gap-4">
                        <div className="flex min-w-0 items-center gap-2.5">
                            <h2 className={`whitespace-nowrap ${appTextDesktop.sectionTitle}`}>
                                Версии
                            </h2>
                            <span
                                className={`inline-flex h-6 min-w-6 shrink-0 items-center justify-center rounded-md bg-panel px-2 text-decorative-accent ${appTextDesktop.counterBadge}`}
                            >
                                {sortedVersions.length}
                            </span>
                        </div>

                        <Button
                            variant="accent"
                            size="sm"
                            onClick={() => setUploadOpen(true)}
                            disabled={isFrozen}
                            className="shrink-0 whitespace-nowrap"
                        >
                            <Upload className="size-3.5" />
                            <span>Загрузить версию</span>
                        </Button>
                    </div>

                    {sortedVersions.length === 0 ? (
                        <div className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-line bg-panel/40 px-6 py-12 text-center">
                            <AudioEmptyIconDesktop className="h-auto w-[220px]" />
                            <div>
                                <p className="text-[15px] font-bold text-ink">
                                    В комнате пока нет версий трека
                                </p>
                                <p className="mt-1 max-w-sm text-[13px] leading-relaxed text-faint">
                                    Загрузите исходный WAV или MP3 — сервис автоматически нарежет поток, построит волну и откроет таймкод-комментарии.
                                </p>
                            </div>
                        </div>
                    ) : (
                        <VersionsList versions={sortedVersions} />
                    )}
                </section>
            </div>

            {/* Модалка загрузки новой версии */}
            <UploadVersionModal
                roomId={room.id}
                open={uploadOpen}
                onClose={() => setUploadOpen(false)}
            />
        </div>
    );
}
