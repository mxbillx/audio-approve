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
import { Button } from "@/shared/components/mobile/button";
import { appTextMobile } from "@/shared/styles/typography";
import type { AccessMode, Room } from "../../../api/contracts";
import { AudioSignalMobile } from "@/shared/components/mobile/audio-signal-icon";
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
        badgeClass: "border border-line bg-bg/80 text-faint",
    },
};

const MOBILE_WAVE_BARS = [
    22, 38, 62, 30, 84, 52, 96, 68, 42, 88, 56, 74, 34, 48, 24,
];

export function RoomsList({ rooms, isLoading, onCreateClick, onSelectRoom }: Props) {
    return (
        <div className="flex flex-col gap-6">
            {/* Верхний баннер рабочего пространства */}
            <section className="relative overflow-hidden rounded-3xl border border-line bg-panel p-5">
                <div className="flex items-start justify-between gap-3">
                    <div>
                        <span className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative-accent">
                            Рабочее пространство
                        </span>

                        <div className="mt-1.5 flex items-center gap-2.5">
                            <h1 className={appTextMobile.pageTitle}>Проекты</h1>
                            {!isLoading && (
                                <span className="inline-flex h-6 min-w-6 items-center justify-center rounded-md border border-line bg-bg/80 px-2 font-mono text-[11px] font-bold tabular-nums text-decorative-accent">
                                    {rooms.length}
                                </span>
                            )}
                        </div>
                    </div>

                    {/* Декоративная мини-волна в правом верхнем углу */}
                    <AudioSignalMobile className="block md:hidden w-40 h-auto" />
                </div>

                <p className="mt-2.5 text-[13px] leading-relaxed text-faint">
                    Управляйте треками и делитесь ссылками на ревью.
                </p>

                <Button
                    variant="accent"
                    size="md"
                    onClick={onCreateClick}
                    className="mt-5 h-11 w-full"
                >
                    <Plus className="size-4 stroke-[2.5]" />
                    <span>Новый проект</span>
                </Button>
            </section>

            {/* Секция списка проектов */}
            <section className="flex flex-col gap-3">
                <h2 className="font-sans text-[17px] font-bold tracking-tight text-ink">
                    Все проекты
                </h2>

                {isLoading ? (
                    <div className="rounded-2xl border border-line bg-panel px-4 py-12 text-center text-[13px] text-faint">
                        Загружаем проекты...
                    </div>
                ) : rooms.length === 0 ? (
                    <div className="flex flex-col items-center gap-3 rounded-2xl border border-dashed border-line bg-panel/60 px-5 py-12 text-center">
                        <p className="text-[15px] font-bold text-ink">Пока нет ни одного проекта</p>
                        <p className="max-w-[260px] text-[13px] leading-relaxed text-faint">
                            Создайте комнату, загрузите версию трека и отправьте ссылку артисту или заказчику.
                        </p>
                        <Button
                            variant="accent"
                            size="md"
                            onClick={onCreateClick}
                            className="mt-1"
                        >
                            <Plus className="size-4 stroke-[2.5]" />
                            <span>Создать первый проект</span>
                        </Button>
                    </div>
                ) : (
                    <div className="flex flex-col gap-3">
                        {rooms.map((room) => {
                            const access = ACCESS_META[room.access_mode] ?? ACCESS_META.public;
                            const AccessIcon = access.Icon;

                            return (
                                <button
                                    key={room.id}
                                    type="button"
                                    onClick={() => onSelectRoom(room.id)}
                                    className="flex w-full flex-col overflow-hidden rounded-2xl border border-line bg-panel text-left transition-all active:scale-[0.99] active:bg-panel-active/55"
                                >
                                    {/* Верхняя часть карточки: иконка, название, бейджи, стрелка */}
                                    <div className="flex items-center justify-between gap-3 p-4">
                                        <div className="flex min-w-0 items-center gap-3.5">
                                            <span className="flex size-11 shrink-0 items-center justify-center rounded-xl border border-line bg-bg/70 text-decorative-accent">
                                                <Folder className="size-5" />
                                            </span>

                                            <div className="min-w-0">
                                                <p className="truncate text-[16px] font-bold text-ink">
                                                    {room.title}
                                                </p>

                                                <div className="mt-1.5 flex flex-wrap items-center gap-1.5">
                                                    <span
                                                        className={`inline-flex items-center gap-1 rounded-md px-2 py-0.5 ${appTextMobile.statusBadge} ${access.badgeClass}`}
                                                    >
                                                        <AccessIcon className="size-3" />
                                                        {access.label}
                                                    </span>

                                                    {room.access_status === "frozen" && (
                                                        <span
                                                            className={`inline-flex items-center gap-1 rounded-md bg-status-hold-bg px-2 py-0.5 text-status-hold-ink ${appTextMobile.statusBadge}`}
                                                        >
                                                            <Snowflake className="size-3" />
                                                            Заморожена
                                                        </span>
                                                    )}
                                                </div>
                                            </div>
                                        </div>

                                        <span className="flex size-9 shrink-0 items-center justify-center rounded-xl border border-line bg-bg/75 text-ink">
                                            <ArrowRight className="size-4" />
                                        </span>
                                    </div>

                                    {/* Нижняя часть карточки: ссылка */}
                                    <div className="flex items-center justify-between gap-2 border-t border-line px-4 py-3">
                                        <a
                                            href={routes.roomShare(room.share_slug)}
                                            onClick={(e) => e.stopPropagation()}
                                            className="flex items-center justify-between gap-2 border-t border-line px-4 py-3 transition-colors active:bg-panel-active"
                                        >
                                            <div className="min-w-0">
                                                <p className="text-[11px] font-medium text-faint">
                                                    Ссылка на плеер
                                                </p>
                                                <p className="mt-0.5 truncate font-mono text-[12px] text-decorative-accent">
                                                    /{room.share_slug}
                                                </p>
                                            </div>
                                        </a>


                                        <ArrowUpRight className="size-4 shrink-0 text-decorative-accent" />
                                    </div>
                                </button>
                            );
                        })}
                    </div>
                )}
            </section>
        </div>
    );
}
