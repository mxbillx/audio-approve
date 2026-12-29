"use client";

import { useSession } from "@/features/auth/model/session";
import { ButtonLink } from "@/shared/components/button-link";
import { routes } from "@/shared/config/routes";

export function NavActions() {
    const session = useSession();

    if (session.status === "authenticated") {
        return (
            <ButtonLink href={routes.rooms()} variant="primary" size="sm">
                Мои проекты
            </ButtonLink>
        );
    }

    return (
        <div className="flex items-center gap-2.5">
            <ButtonLink
                href={routes.login()}
                variant="ghost"
                size="sm"
                className="hidden sm:inline-flex"
            >
                Войти
            </ButtonLink>
            <ButtonLink href={routes.login()} variant="primary" size="sm">
                Создать комнату
            </ButtonLink>
        </div>
    );
}
