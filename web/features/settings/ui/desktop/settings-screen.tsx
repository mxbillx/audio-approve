"use client";

import { ArrowLeft, Disc, Feather, LogOut, Moon, Sparkles, Sun } from "lucide-react";
import type { User } from "@/features/auth/api/contracts";
import { ErrorNote } from "@/shared/components/desktop/error-note";
import { QuotaBar } from "@/shared/components/desktop/quota-bar";
import { ThemeCard } from "@/shared/components/desktop/theme-card";
import { appTextDesktop } from "@/shared/styles/typography";
import type { SubscriptionMeResponse } from "../../api/contracts";
import {
    calcUsagePercent,
    formatMaxDuration,
    formatStorage,
} from "../../model/format-quota";
import { useSettingsStore } from "../../model/use-settings-store";
import { DARK_THEMES, LIGHT_THEMES } from "@/shared/config/themes";

type Props = {
    user: User;
    subscription: SubscriptionMeResponse | null;
    isLoading: boolean;
    error: string | null;
    onBack: () => void;
    onLogout: () => Promise<void>;
};

export function DesktopSettingsScreen({
    user,
    subscription,
    isLoading,
    error,
    onBack,
    onLogout,
}: Props) {
    const theme = useSettingsStore((s) => s.theme);
    const setTheme = useSettingsStore((s) => s.setTheme);
    const confirmLogout = useSettingsStore((s) => s.confirmLogout);
    const setConfirmLogout = useSettingsStore((s) => s.setConfirmLogout);

    const isPro = subscription?.plan_tier === "pro";

    return (
        <div className="flex flex-col gap-6">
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
                <span className={appTextDesktop.eyebrow}>Настройки аккаунта</span>
            </div>

            {error && <ErrorNote text={error} />}

            <div className="grid grid-cols-[280px_1fr] items-start gap-8">
                <aside className="flex flex-col gap-5 rounded-3xl border border-line bg-panel p-6">
                    <div>
                        <p className="font-sans text-[11px] font-bold uppercase tracking-[0.08em] text-faint">
                            Аккаунт
                        </p>
                        <p className="mt-2 break-all text-[15px] font-bold text-ink">
                            {user.email}
                        </p>
                    </div>

                    <div className="flex items-center justify-between border-t border-line pt-4">
                        <span className="text-[12px] font-medium text-faint">Текущий план</span>
                        {isLoading ? (
                            <span className="h-6 w-14 rounded-full bg-bg/80" />
                        ) : (
                            <span
                                className={`inline-flex items-center gap-1 rounded-full px-3 py-1 font-mono text-[11px] font-bold uppercase ${isPro
                                    ? "bg-accent text-accent-ink"
                                    : "border border-line bg-bg/80 text-faint"
                                    }`}
                            >
                                {isPro && <Sparkles className="size-3" />}
                                {subscription?.plan_tier ?? "free"}
                            </span>
                        )}
                    </div>

                    <div className="border-t border-line pt-4">
                        {!confirmLogout ? (
                            <button
                                type="button"
                                onClick={() => setConfirmLogout(true)}
                                className="inline-flex h-10 w-full cursor-pointer items-center justify-center gap-2 rounded-xl border border-line bg-bg/75 px-4 text-[13px] font-semibold text-status-rejected-ink transition-colors hover:border-status-rejected-ink/40 hover:bg-status-rejected-bg/40"
                            >
                                <LogOut className="size-4" />
                                <span>Выйти из аккаунта</span>
                            </button>
                        ) : (
                            <div className="flex flex-col gap-2">
                                <p className="text-[12px] font-medium text-ink">
                                    Точно выйти из аккаунта?
                                </p>
                                <div className="flex items-center gap-2">
                                    <button
                                        type="button"
                                        onClick={() => void onLogout()}
                                        className="inline-flex h-9 flex-1 cursor-pointer items-center justify-center rounded-lg bg-status-rejected-ink px-3 text-[12px] font-semibold text-white"
                                    >
                                        Да, выйти
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setConfirmLogout(false)}
                                        className="inline-flex h-9 cursor-pointer items-center justify-center rounded-lg bg-bg px-3 text-[12px] font-medium text-ink"
                                    >
                                        Отмена
                                    </button>
                                </div>
                            </div>
                        )}
                    </div>
                </aside>
                <div className="flex flex-col gap-6">
                    <section className="rounded-3xl border border-line bg-panel p-6">
                        <h2 className="font-sans text-[18px] font-bold tracking-tight text-ink">
                            Оформление интерфейса
                        </h2>
                        <p className="mt-1 text-[13px] text-faint">
                            Выберите комфортную цветовую схему для студии
                        </p>

                        {/* Сетка карточек тем (удобнее всего сделать grid-cols-2) */}
                        <div className="grid grid-cols-2 gap-2.5">
                            {LIGHT_THEMES.map((id) => (
                                <ThemeCard key={id} id={id} />
                            ))}
                        </div>

                        <div className="grid grid-cols-2 gap-2.5">
                            {DARK_THEMES.map((id) => (
                                <ThemeCard key={id} id={id} />
                            ))}
                        </div>
                    </section>

                    <section className="rounded-3xl border border-line bg-panel p-6">
                        <h2 className="font-sans text-[18px] font-bold tracking-tight text-ink">
                            Лимиты и использование
                        </h2>
                        <p className="mt-1 text-[13px] text-faint">
                            Актуальные квоты вашего тарифного плана
                        </p>

                        {isLoading || !subscription ? (
                            <p className="mt-5 text-[13px] text-faint">
                                Загружаем данные подписки...
                            </p>
                        ) : (
                            <div className="mt-5 flex flex-col gap-4">
                                <div className="grid grid-cols-2 gap-3.5">
                                    <QuotaBar
                                        label="Активные комнаты"
                                        value={`${subscription.rooms_used} из ${subscription.max_rooms}`}
                                        percent={calcUsagePercent(
                                            subscription.rooms_used,
                                            subscription.max_rooms
                                        )}
                                    />
                                    <QuotaBar
                                        label="Облачное хранилище"
                                        value={`${formatStorage(subscription.storage_used_bytes)} из ${formatStorage(subscription.max_storage_bytes)}`}
                                        percent={calcUsagePercent(
                                            subscription.storage_used_bytes,
                                            subscription.max_storage_bytes
                                        )}
                                    />
                                </div>

                                <div className="flex flex-wrap items-center gap-2 font-mono text-[11px] font-medium text-faint">
                                    <span className="rounded-lg border border-line bg-bg/70 px-3 py-1.5">
                                        Версий в комнате: до {subscription.max_versions}
                                    </span>
                                    <span className="rounded-lg border border-line bg-bg/70 px-3 py-1.5">
                                        Размер файла: до {formatStorage(subscription.max_file_size_bytes)}
                                    </span>
                                    <span className="rounded-lg border border-line bg-bg/70 px-3 py-1.5">
                                        Длительность: до {formatMaxDuration(subscription.max_audio_duration_ms)}
                                    </span>
                                    <span className="rounded-lg border border-line bg-bg/70 px-3 py-1.5">
                                        Загрузки:{" "}
                                        {subscription.max_uploads === null
                                            ? "без лимита"
                                            : `${subscription.uploads_used} из ${subscription.max_uploads}`}
                                    </span>
                                </div>
                            </div>
                        )}
                    </section>
                </div>
            </div>
        </div>
    );
}
