"use client";

import type { User } from "@/features/auth/api/contracts";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";
import { DesktopRoomsScreen } from "./desktop/rooms-screen";
import { MobileRoomsScreen } from "./mobile/rooms-screen";

type Props = {
    user: User;
    onLogout: () => void;
};

export function RoomsCross({ user, onLogout }: Props) {
    const isDesktop = useIsDesktop();
    if (isDesktop === null) return <div className="min-h-dvh bg-bg" />;

    return isDesktop ? (
        <DesktopRoomsScreen user={user} onLogout={onLogout} />
    ) : (
        <MobileRoomsScreen user={user} onLogout={onLogout} />
    );
}
