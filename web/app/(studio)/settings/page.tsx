"use client";

import { useRouter } from "next/navigation";
import { useLogoutMutation } from "@/features/auth/api/queries";
import { signOut, useSession } from "@/features/auth/model/session";
import { useMySubscriptionQuery } from "@/features/settings/api/queries";
import { useSettingsStore } from "@/features/settings/model/use-settings-store";
import { DesktopSettingsScreen } from "@/features/settings/ui/desktop/settings-screen";
import { MobileSettingsScreen } from "@/features/settings/ui/mobile/settings-screen";
import { isApiError } from "@/shared/api/api-error";
import { routes } from "@/shared/config/routes";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";

export default function SettingsPage() {
    const router = useRouter();
    const isDesktop = useIsDesktop();
    const session = useSession();
    const logoutMutation = useLogoutMutation();
    const resetSettingsStore = useSettingsStore((s) => s.reset);

    const subQuery = useMySubscriptionQuery(session.status === "authenticated");

    if (isDesktop === null || !session.user) {
        return null;
    }

    const errorMessage = subQuery.error
        ? isApiError(subQuery.error) && subQuery.error.code === "network"
            ? "Сервер временно недоступен"
            : "Не удалось загрузить данные подписки"
        : null;

    const handleLogout = async () => {
        resetSettingsStore();
        try {
            await logoutMutation.mutateAsync();
        } finally {
            signOut();
            router.replace(routes.login());
        }
    };

    const handleBack = () => {
        resetSettingsStore();
        router.push(routes.rooms());
    };

    return isDesktop ? (
        <DesktopSettingsScreen
            user={session.user}
            subscription={subQuery.data ?? null}
            isLoading={subQuery.isLoading}
            error={errorMessage}
            onBack={handleBack}
            onLogout={handleLogout}
        />
    ) : (
        <MobileSettingsScreen
            user={session.user}
            subscription={subQuery.data ?? null}
            isLoading={subQuery.isLoading}
            error={errorMessage}
            onBack={handleBack}
            onLogout={handleLogout}
        />
    );
}
