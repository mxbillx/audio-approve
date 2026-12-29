import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ApiError } from "@/shared/api/api-error";
import { useSharedRoomStore } from "../model/use-shared-room-store";
import type {
    CommentStatus,
    CreateCommentRequest,
    UnlockRoomRequest,
    ViewRoomResponse,
} from "./contracts";
import {
    createSharedComment,
    deleteComment,
    getSharedRoom,
    setCommentStatus,
    unlockSharedRoom,
} from "./requests";

export const sharedRoomKeys = {
    all: ["shared-rooms"] as const,
    room: (slug: string, token?: string | null) =>
        [...sharedRoomKeys.all, slug, token ?? "anon"] as const,
};

export function useSharedRoomQuery(slug: string, bearerToken?: string | null) {
    return useQuery({
        queryKey: sharedRoomKeys.room(slug, bearerToken),
        queryFn: async () => {
            try {
                return await getSharedRoom(slug, bearerToken);
            } catch (err) {
                if (
                    bearerToken &&
                    err instanceof ApiError &&
                    (err.status === 401 || err.code === "invalid_guest_token")
                ) {
                    useSharedRoomStore.getState().clearGuestToken(slug);
                }
                throw err;
            }
        },
        enabled: Boolean(slug),
        retry: false,
    });
}

export function useUnlockSharedRoomMutation(slug: string) {
    return useMutation({
        mutationFn: (body: UnlockRoomRequest) => unlockSharedRoom(slug, body),
    });
}

export function useCreateCommentMutation(slug: string, bearerToken?: string | null) {
    const queryClient = useQueryClient();
    const queryKey = sharedRoomKeys.room(slug, bearerToken);

    return useMutation({
        mutationFn: (body: CreateCommentRequest) =>
            createSharedComment(slug, body, bearerToken),
        onSuccess: (created) => {
            queryClient.setQueryData<ViewRoomResponse>(queryKey, (prev) => {
                if (!prev) return prev;
                const nextComments = [...prev.comments, created].sort(
                    (a, b) =>
                        a.timestamp_ms - b.timestamp_ms ||
                        a.created_at.localeCompare(b.created_at)
                );
                return { ...prev, comments: nextComments };
            });
        },
    });
}

export function useSetCommentStatusMutation(
    slug: string,
    roomId: string,
    bearerToken?: string | null
) {
    const queryClient = useQueryClient();
    const queryKey = sharedRoomKeys.room(slug, bearerToken);

    return useMutation({
        mutationFn: ({ commentId, status }: { commentId: string; status: CommentStatus }) =>
            setCommentStatus(roomId, commentId, { status }),
        onSuccess: (updated) => {
            queryClient.setQueryData<ViewRoomResponse>(queryKey, (prev) => {
                if (!prev) return prev;
                return {
                    ...prev,
                    comments: prev.comments.map((c) => (c.id === updated.id ? updated : c)),
                };
            });
        },
    });
}

export function useDeleteCommentMutation(
    slug: string,
    roomId: string,
    bearerToken?: string | null
) {
    const queryClient = useQueryClient();
    const queryKey = sharedRoomKeys.room(slug, bearerToken);

    return useMutation({
        mutationFn: (commentId: string) => deleteComment(roomId, commentId),
        onSuccess: (_, commentId) => {
            queryClient.setQueryData<ViewRoomResponse>(queryKey, (prev) => {
                if (!prev) return prev;
                return {
                    ...prev,
                    comments: prev.comments.filter(
                        (c) => c.id !== commentId && c.parent_id !== commentId
                    ),
                };
            });
        },
    });
}
