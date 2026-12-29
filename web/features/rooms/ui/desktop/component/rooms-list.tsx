"use client";

import {
    ArrowRight,
    ArrowUpRight,
    EyeOff,
    Folder,
    Globe,
    Lock,
    Plus,
    Snowflake,
} from "lucide-react";
import { Button } from "@/shared/components/desktop/button";
import { appTextDesktop } from "@/shared/styles/typography";
import type { AccessMode, Room } from "../../../api/contracts";
import { AudioSignalDesktop } from "@/shared/components/desktop/audio-signal-icon";
import { routes } from "@/shared/config/routes";

type Props = {
    rooms: Room[];
    isLoading: boolean;
    onCreateClick: () => void;
    onSelectRoom: (roomId: string) => void;
};

const ACCESS_META: Record<
    AccessMode,
    { label: string; Icon: typeof Globe; badgeClass: string }
> = {
    public: {
        label: "Публичная",
        Icon: Globe,
        badgeClass: "bg-status-resolved-bg text-status-resolved-ink",
    },
    password: {
        label: "По паролю",
        Icon: Lock,
        badgeClass: "bg-status-progress-bg text-status-progress-ink",
    },
    private: {
        label: "Приватная",
        Icon: EyeOff,
        badgeClass: "bg-bg/80 text-faint border border-line",
    },
};

const HERO_WAVE_BARS = [
    18, 28, 42, 68, 34, 86, 52, 96, 64, 44, 78, 100, 58, 82, 46, 72, 38, 56, 30, 20,
];

export function RoomsList({ rooms, isLoading, onCreateClick, onSelectRoom }: Props) {
    return (
        <div className="flex flex-col gap-8">
            {/* Верхний баннер рабочего пространства */}
            <section className="relative flex items-center justify-between gap-8 overflow-hidden rounded-3xl border border-line bg-panel p-8">
                <div className="relative z-10 flex max-w-lg flex-col items-start">
                    <span className="font-sans text-[11px] font-bold uppercase tracking-[0.08em] text-decorative-accent">
                        Рабочее пространство
                    </span>

                    <div className="mt-2 flex items-center gap-3">
                        <h1 className={appTextDesktop.pageTitle}>Проекты</h1>
                        {!isLoading && (
                            <span className="inline-flex h-6 min-w-6 items-center justify-center rounded-md border border-line bg-bg/80 px-2 font-mono text-[11px] font-bold tabular-nums text-decorative-accent">
                                {rooms.length}
                            </span>
                        )}
                    </div>

                    <p className="mt-2.5 text-[14px] leading-relaxed text-faint">
                        Управляйте треками и делитесь ссылками на ревью.
                    </p>

                    <Button
                        variant="accent"
                        size="md"
                        onClick={onCreateClick}
                        className="mt-6"
                    >
                        <Plus className="size-4 stroke-[2.5]" />
                        <span>Новый проект</span>
                    </Button>
                </div>

                {/* Декоративная волна справа как на макете */}
                <AudioSignalDesktop className="hidden md:block w-[310px] h-[132px]" />
            </section>
            {/* Секция таблицы проектов */}
            <section className="flex flex-col gap-3.5">
                <h2 className="font-sans text-[18px] font-bold tracking-tight text-ink">
                    Все проекты
                </h2>

                {isLoading ? (
                    <div className="rounded-2xl border border-line bg-panel px-6 py-14 text-center text-[13px] text-faint">
                        Загружаем проекты...
                    </div>
                ) : rooms.length === 0 ? (
                    <div className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-line bg-panel/60 px-6 py-16 text-center">
                        <p className="text-[16px] font-bold text-ink">Пока нет ни одного проекта</p>
                        <p className="max-w-sm text-[13px] leading-relaxed text-faint">
                            Создайте первую комнату, загрузите версии и отправьте ссылку артисту или заказчику.
                        </p>
                        <Button variant="accent" size="md" onClick={onCreateClick} className="mt-1">
                            <Plus className="size-4 stroke-[2.5]" />
                            <span>Создать комнату</span>
                        </Button>
                    </div>
                ) : (
                    <div className="overflow-hidden rounded-2xl border border-line bg-panel">
                        {/* Заголовок колонок */}
                        <div className="grid grid-cols-[1.3fr_180px_1.1fr_130px] items-center border-b border-line px-6 py-3 text-[11px] font-semibold text-faint">
                            <span>Название проекта</span>
                            <span>Доступ</span>
                            <span>Ссылка на плеер</span>
                            <span />
                        </div>

                        <div className="divide-y divide-line">
                            {rooms.map((room) => {
                                const access = ACCESS_META[room.access_mode] ?? ACCESS_META.public;
                                const AccessIcon = access.Icon;

                                return (
                                    <button
                                        key={room.id}
                                        type="button"
                                        onClick={() => onSelectRoom(room.id)}
                                        className="group grid w-full cursor-pointer grid-cols-[1.3fr_180px_1.1fr_130px] items-center px-6 py-4 text-left transition-colors hover:bg-panel-active/55"
                                    >
                                        {/* Колонка 1: Иконка + название */}
                                        <div className="flex min-w-0 items-center gap-3.5 pr-4">
                                            <span className="flex size-9 shrink-0 items-center justify-center rounded-xl border border-line bg-bg/70 text-decorative-accent transition-colors group-hover:text-ink">
                                                <Folder className="size-4" />
                                            </span>

                                            <div className="flex min-w-0 items-center gap-2">
                                                <span className="truncate text-[15px] font-semibold text-ink">
                                                    {room.title}
                                                </span>

                                                {room.access_status === "frozen" && (
                                                    <span
                                                        className={`inline-flex shrink-0 items-center gap-1 rounded-full bg-status-hold-bg px-2 py-0.5 text-status-hold-ink ${appTextDesktop.statusBadge}`}
                                                    >
                                                        <Snowflake className="size-3" />
                                                        Заморожена
                                                    </span>
                                                )}
                                            </div>
                                        </div>

                                        {/* Колонка 2: Доступ */}
                                        <div>
                                            <span
                                                className={`inline-flex items-center gap-1.5 rounded-full px-3 py-1 ${appTextDesktop.statusBadge} ${access.badgeClass}`}
                                            >
                                                <AccessIcon className="size-3" />
                                                {access.label}
                                            </span>
                                        </div>

                                        {/* Колонка 3: Ссылка */}
                                        <div className="flex min-w-0 items-center gap-1 pr-4 font-mono text-[12px] transition-colors group-hover:text-ink">
                                            <a
                                                href={routes.roomShare(room.share_slug)}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                                onClick={(e) => e.stopPropagation()}
                                                className="group/link flex w-fit max-w-full min-w-0 items-center gap-1 pr-4 font-mono text-[12px] text-decorative-accent transition-colors hover:text-ink"
                                            >
                                                <span className="truncate">/{room.share_slug}</span>
                                                <ArrowUpRight className="size-3.5 shrink-0 opacity-70 transition-transform group-hover/link:translate-x-0.5 group-hover/link:-translate-y-0.5 group-hover/link:opacity-100" />
                                            </a>
                                        </div>

                                        {/* Колонка 4: Кнопка «Открыть» */}
                                        <div className="flex justify-end">
                                            <span className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-line bg-bg/75 px-3 text-[12px] font-semibold text-ink transition-colors group-hover:border-ink/30 group-hover:bg-bg">
                                                <ArrowRight className="size-3.5 text-faint group-hover:text-ink" />
                                                <span>Открыть</span>
                                            </span>
                                        </div>
                                    </button>
                                );
                            })}
                        </div>
                    </div>
                )}
            </section>
        </div>
    );
}
