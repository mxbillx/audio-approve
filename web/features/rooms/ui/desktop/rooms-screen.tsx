"use client";

import type { User } from "@/features/auth/api/contracts";
import { ErrorNote } from "@/shared/components/desktop/error-note";
import type { CreateRoomRequest } from "../../api/contracts";
import {
    useCreateRoomMutation,
    useRoomDetailQuery,
    useRoomsListQuery,
} from "../../api/queries";
import { mapRoomError } from "../../model/errors";
import { useRoomsStore } from "../../model/use-rooms-store";
import { CreateRoomForm } from "./component/create-room-form";
import { RoomsList } from "./component/rooms-list";
import { RoomDetail } from "./room-detail";

type Props = {
    user?: User;
    onLogout?: () => void;
};

export function DesktopRoomsScreen(_props: Props) {
    const { view, openList, openCreate, openRoom } = useRoomsStore();

    const listQuery = useRoomsListQuery();
    const detailQuery = useRoomDetailQuery(view.name === "detail" ? view.roomId : null);
    const createMutation = useCreateRoomMutation();

    const errorByView = {
        list: listQuery.error,
        create: createMutation.error,
        detail: detailQuery.error,
    } as const;

    const rawError = errorByView[view.name];

    const handleCreate = async (payload: CreateRoomRequest) => {
        try {
            const created = await createMutation.mutateAsync(payload);
            openRoom(created.id);
        } catch {
            // Ошибка отобразится через createMutation.error
        }
    };

    return (
        <>
            {rawError && <ErrorNote text={mapRoomError(rawError)} />}

            {view.name === "list" && (
                <RoomsList
                    rooms={listQuery.data ?? []}
                    isLoading={listQuery.isLoading}
                    onCreateClick={openCreate}
                    onSelectRoom={openRoom}
                />
            )}

            {view.name === "create" && (
                <CreateRoomForm
                    isSubmitting={createMutation.isPending}
                    onBack={() => {
                        createMutation.reset();
                        openList();
                    }}
                    onSubmit={handleCreate}
                />
            )}

            {view.name === "detail" && (
                <RoomDetail
                    room={detailQuery.data ?? null}
                    isLoading={detailQuery.isLoading}
                    onBack={openList}
                />
            )}
        </>
    );
}
