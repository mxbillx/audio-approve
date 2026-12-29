import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { CreateRoomRequest, UpdateRoomRequest } from "./contracts";
import { createRoom, deleteRoom, getRoom, listRooms, updateRoom } from "./requests";

// Единый реестр ключей кэша — чтобы нигде не ошибиться в строках
export const roomKeys = {
    all: ["rooms"] as const,
    lists: () => [...roomKeys.all, "list"] as const,
    details: () => [...roomKeys.all, "detail"] as const,
    detail: (id: string) => [...roomKeys.details(), id] as const,
};

export function useRoomsListQuery(enabled = true) {
    return useQuery({
        queryKey: roomKeys.lists(),
        queryFn: listRooms,
        enabled,
    });
}

export function useRoomDetailQuery(roomId: string | null) {
    return useQuery({
        queryKey: roomKeys.detail(roomId ?? ""),
        queryFn: () => getRoom(roomId!),
        enabled: Boolean(roomId),
        refetchInterval: (query) => {
            const versions = query.state.data?.versions;
            const isProcessing = versions?.some(
                (v) => v.processing_status === "pending" || v.processing_status === "processing"
            );
            return isProcessing ? 3000 : false;
        },
    });
}


export function useCreateRoomMutation() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (body: CreateRoomRequest) => createRoom(body),
        onSuccess: () => {
            void queryClient.invalidateQueries({ queryKey: roomKeys.lists() });
        },
    });
}

export function useUpdateRoomMutation(roomId: string) {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (body: UpdateRoomRequest) => updateRoom(roomId, body),
        onSuccess: (updated) => {
            // Обновляем и кэш конкретной комнаты, и общий список
            queryClient.setQueryData(roomKeys.detail(roomId), (prev: unknown) =>
                prev && typeof prev === "object" ? { ...prev, ...updated } : undefined
            );
            void queryClient.invalidateQueries({ queryKey: roomKeys.lists() });
        },
    });
}

export function useDeleteRoomMutation() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (roomId: string) => deleteRoom(roomId),
        onSuccess: (_, roomId) => {
            queryClient.removeQueries({ queryKey: roomKeys.detail(roomId) });
            void queryClient.invalidateQueries({ queryKey: roomKeys.lists() });
        },
    });
}
