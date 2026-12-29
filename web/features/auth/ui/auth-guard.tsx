"use client";

import { useEffect, type ReactNode } from "react";
import { useRouter } from "next/navigation";
import { routes } from "@/shared/config/routes";
import type { User } from "../api/contracts";
import { useLogoutMutation } from "../api/queries";
import { signOut, useSession } from "../model/session";

type Props = {
    children: (props: { user: User; onLogout: () => Promise<void> }) => ReactNode;
};

export function AuthGuard({ children }: Props) {
    const router = useRouter();
    const session = useSession();
    const logoutMutation = useLogoutMutation();

    useEffect(() => {
        if (session.status === "anonymous") {
            router.replace(routes.login());
        }
    }, [session.status, router]);

    const handleLogout = async () => {
        try {
            await logoutMutation.mutateAsync();
        } finally {
            signOut();
            router.replace(routes.login());
        }
    };

    if (session.status === "restoring" || session.status === "anonymous" || !session.user) {
        return (
            <div className="flex min-h-dvh items-center justify-center bg-bg text-[13px] text-faint">
                Загружаем студию...
            </div>
        );
    }

    return <>{children({ user: session.user, onLogout: handleLogout })}</>;
}
