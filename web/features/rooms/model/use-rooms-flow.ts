import { useCallback, useEffect, useState } from "react";
import type { CreateRoomRequest, Room, RoomDetail } from "../api/contracts";
import { createRoom, getRoom, listRooms } from "../api/requests";
import { mapRoomError } from "./errors";

export type RoomsView =
    | { name: "list" }
    | { name: "create" }
    | { name: "detail"; roomId: string };

export function useRoomsFlow() {
    const [view, setView] = useState<RoomsView>({ name: "list" });

    const [rooms, setRooms] = useState<Room[]>([]);
    const [isLoadingList, setIsLoadingList] = useState(true);

    const [activeRoom, setActiveRoom] = useState<RoomDetail | null>(null);
    const [isLoadingDetail, setIsLoadingDetail] = useState(false);

    const [isSubmitting, setIsSubmitting] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const fetchRooms = useCallback(async () => {
        setIsLoadingList(true);
        setError(null);
        try {
            const data = await listRooms();
            setRooms(data ?? []);
        } catch (err) {
            setError(mapRoomError(err));
        } finally {
            setIsLoadingList(false);
        }
    }, []);

    useEffect(() => {
        void fetchRooms();
    }, [fetchRooms]);

    const openList = useCallback(() => {
        setError(null);
        setActiveRoom(null);
        setView({ name: "list" });
        void fetchRooms();
    }, [fetchRooms]);

    const openCreate = useCallback(() => {
        setError(null);
        setView({ name: "create" });
    }, []);

    const openRoom = useCallback(async (roomId: string) => {
        setError(null);
        setActiveRoom(null);
        setView({ name: "detail", roomId });
        setIsLoadingDetail(true);
        try {
            const detail = await getRoom(roomId);
            setActiveRoom(detail);
        } catch (err) {
            setError(mapRoomError(err));
        } finally {
            setIsLoadingDetail(false);
        }
    }, []);

    const submitCreate = useCallback(
        async (payload: CreateRoomRequest) => {
            setError(null);
            setIsSubmitting(true);
            try {
                const created = await createRoom(payload);
                // Обновляем локальный список и сразу открываем детали созданной комнаты
                setRooms((prev) => [created, ...prev]);
                await openRoom(created.id);
            } catch (err) {
                setError(mapRoomError(err));
            } finally {
                setIsSubmitting(false);
            }
        },
        [openRoom]
    );

    return {
        view,
        rooms,
        isLoadingList,
        activeRoom,
        isLoadingDetail,
        isSubmitting,
        error,
        openList,
        openCreate,
        openRoom,
        submitCreate,
    };
}
