"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Settings } from "lucide-react";
import { useSession } from "@/features/auth/model/session";
import { Wordmark as DesktopWordmark } from "@/shared/components/desktop/wordmark";
import { Wordmark as MobileWordmark } from "@/shared/components/mobile/wordmark";
import { routes } from "@/shared/config/routes";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";
import { Button as DesktopButton } from "../desktop/button";
import { Button as MobileButton } from "../mobile/button";

export function StudioHeader() {
    const pathname = usePathname();
    const isDesktop = useIsDesktop();
    const session = useSession();

    if (isDesktop === null) return null;

    const userEmail = session.user?.email;
    const isSettingsPage = pathname === routes.settings();

    if (isDesktop) {
        return (
            <header className="sticky top-0 z-40 border-b border-line bg-bg/85 backdrop-blur-xl">
                <div className="mx-auto flex h-16 w-full max-w-4xl items-center justify-between px-8">
                    <Link href={routes.home()} aria-label="На главную">
                        <DesktopWordmark />
                    </Link>

                    <div className="flex items-center gap-4">
                        {userEmail && (
                            <span className="text-[13px] font-medium text-faint">
                                {userEmail}
                            </span>
                        )}

                        {!isSettingsPage && (
                            <Link href={routes.settings()}>
                                <DesktopButton
                                    variant="ghost"
                                    size="sm"
                                    className="border border-line bg-panel/60"
                                >
                                    <Settings className="size-3.5 text-faint" />
                                    <span>Настройки</span>
                                </DesktopButton>
                            </Link>
                        )}
                    </div>
                </div>
            </header>
        );
    }

    return (
        <header className="sticky top-0 z-40 border-b border-line bg-bg/85 backdrop-blur-xl">
            <div className="mx-auto flex h-13 w-full max-w-lg items-center justify-between gap-3 px-5">
                <Link href={routes.home()} aria-label="На главную">
                    <MobileWordmark />
                </Link>

                <div className="flex min-w-0 items-center gap-2">
                    {userEmail && (
                        <span className="max-w-[130px] truncate text-[12px] font-medium text-faint">
                            {userEmail}
                        </span>
                    )}

                    {!isSettingsPage && (
                        <Link href={routes.settings()} className="block">
                            <MobileButton
                                variant="ghost"
                                size="md"
                                className="h-11 w-full border border-line bg-panel/75 px-3 text-[13px] font-semibold text-ink"
                            >
                                <Settings className="size-4 shrink-0 text-faint" />
                                <span className="truncate">Настройки</span>
                            </MobileButton>
                        </Link>
                    )}
                </div>
            </div>
        </header>
    );
}
