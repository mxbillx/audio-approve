"use client";

import { useRouter } from "next/navigation";
import { useSession } from "@/features/auth/model/session";
import { useRoomsListQuery } from "@/features/rooms/api/queries";
import { mapRoomError } from "@/features/rooms/model/errors";
import { RoomsList as DesktopRoomsList } from "@/features/rooms/ui/desktop/component/rooms-list";
import { RoomsList as MobileRoomsList } from "@/features/rooms/ui/mobile/component/rooms-list";
import { ErrorNote as DesktopErrorNote } from "@/shared/components/desktop/error-note";
import { ErrorNote as MobileErrorNote } from "@/shared/components/mobile/error-note";
import { routes } from "@/shared/config/routes";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";

export default function RoomsPage() {
    const router = useRouter();
    const isDesktop = useIsDesktop();
    const session = useSession();

    const listQuery = useRoomsListQuery(session.status === "authenticated");

    if (isDesktop === null) return null;

    return isDesktop ? (
        <>
            {listQuery.error && <DesktopErrorNote text={mapRoomError(listQuery.error)} />}
            <DesktopRoomsList
                rooms={listQuery.data ?? []}
                isLoading={listQuery.isLoading}
                onCreateClick={() => router.push(routes.roomCreate())}
                onSelectRoom={(id) => router.push(routes.roomDetail(id))}
            />
        </>
    ) : (
        <>
            {listQuery.error && <MobileErrorNote text={mapRoomError(listQuery.error)} />}
            <MobileRoomsList
                rooms={listQuery.data ?? []}
                isLoading={listQuery.isLoading}
                onCreateClick={() => router.push(routes.roomCreate())}
                onSelectRoom={(id) => router.push(routes.roomDetail(id))}
            />
        </>
    );
}
