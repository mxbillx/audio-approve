"use client";

import { ArrowLeft, Disc, Feather, LogOut, Moon, Sparkles, Sun } from "lucide-react";
import type { User } from "@/features/auth/api/contracts";
import { ErrorNote } from "@/shared/components/mobile/error-note";
import { QuotaBar } from "@/shared/components/mobile/quota-bar";
import { ThemeCard } from "@/shared/components/mobile/theme-card";
import { appTextMobile } from "@/shared/styles/typography";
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

export function MobileSettingsScreen({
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
            <div>
                <button
                    type="button"
                    onClick={onBack}
                    className="-ml-2 inline-flex min-h-10 items-center gap-1.5 px-2 text-[13px] font-medium text-nav-muted transition-colors active:text-ink"
                >
                    <ArrowLeft className="size-4" />
                    <span>Проекты</span>
                </button>

                <p className={`${appTextMobile.eyebrow} mt-2`}>Профиль</p>
                <h1 className={`mt-1 ${appTextMobile.pageTitle}`}>Настройки</h1>
            </div>

            {error && <ErrorNote text={error} />}

            <section className="rounded-3xl border border-line bg-panel p-5">
                <div className="flex items-center justify-between gap-3">
                    <div className="min-w-0">
                        <p className="text-[11px] font-medium text-faint">Почта аккаунта</p>
                        <p className="mt-0.5 truncate text-[15px] font-bold text-ink">
                            {user.email}
                        </p>
                    </div>

                    {isLoading ? (
                        <span className="h-6 w-14 rounded-full bg-bg/80" />
                    ) : (
                        <span
                            className={`inline-flex shrink-0 items-center gap-1 rounded-full px-3 py-1 font-mono text-[11px] font-bold uppercase ${isPro
                                ? "bg-accent text-accent-ink"
                                : "border border-line bg-bg/80 text-faint"
                                }`}
                        >
                            {isPro && <Sparkles className="size-3" />}
                            {subscription?.plan_tier ?? "free"}
                        </span>
                    )}
                </div>

                {!isLoading && subscription && (
                    <div className="mt-5 flex flex-col gap-4 border-t border-line pt-4">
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
                        {subscription.max_uploads !== null && (
                            <QuotaBar
                                label="Всего загрузок"
                                value={`${subscription.uploads_used} из ${subscription.max_uploads}`}
                                percent={calcUsagePercent(
                                    subscription.uploads_used,
                                    subscription.max_uploads
                                )}
                            />
                        )}

                        <div className="flex flex-wrap items-center gap-1.5 pt-1 font-mono text-[11px] font-medium text-faint">
                            <span className="rounded-md bg-bg/80 px-2 py-1">
                                До {subscription.max_versions} версий в комнате
                            </span>
                            <span className="rounded-md bg-bg/80 px-2 py-1">
                                Файл до {formatStorage(subscription.max_file_size_bytes)}
                            </span>
                            <span className="rounded-md bg-bg/80 px-2 py-1">
                                До {formatMaxDuration(subscription.max_audio_duration_ms)}
                            </span>
                        </div>
                    </div>
                )}
            </section>

            <section className="flex flex-col gap-2.5">
                <h2 className="font-sans text-[16px] font-bold text-ink">Оформление</h2>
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

            <section className="pt-2">
                {!confirmLogout ? (
                    <button
                        type="button"
                        onClick={() => setConfirmLogout(true)}
                        className="inline-flex h-12 w-full items-center justify-center gap-2 rounded-2xl border border-line bg-panel text-[14px] font-semibold text-status-rejected-ink transition-colors active:bg-panel-active/60"
                    >
                        <LogOut className="size-4" />
                        <span>Выйти из аккаунта</span>
                    </button>
                ) : (
                    <div className="flex flex-col gap-2.5 rounded-2xl border border-status-rejected-ink/25 bg-status-rejected-bg/40 p-4">
                        <p className="text-[13px] font-bold text-ink">
                            Выйти из аккаунта {user.email}?
                        </p>
                        <div className="flex items-center gap-2">
                            <button
                                type="button"
                                onClick={() => void onLogout()}
                                className="inline-flex h-10 flex-1 items-center justify-center rounded-xl bg-status-rejected-ink px-4 text-[13px] font-semibold text-white"
                            >
                                Да, выйти
                            </button>
                            <button
                                type="button"
                                onClick={() => setConfirmLogout(false)}
                                className="inline-flex h-10 items-center justify-center rounded-xl bg-bg px-4 text-[13px] font-medium text-ink"
                            >
                                Отмена
                            </button>
                        </div>
                    </div>
                )}
            </section>
        </div>
    );
}
