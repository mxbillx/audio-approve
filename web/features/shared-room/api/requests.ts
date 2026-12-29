import { api } from "@/shared/api/client";
import type {
    Comment,
    CreateCommentRequest,
    SetCommentStatusRequest,
    UnlockRoomRequest,
    UnlockRoomResponse,
    ViewRoomResponse,
} from "./contracts";

function bearerHeaders(token?: string | null) {
    return token ? { Authorization: `Bearer ${token}` } : undefined;
}

// GET /api/s/{share_slug}
export function getSharedRoom(slug: string, bearerToken?: string | null) {
    return api.request<ViewRoomResponse>(`/s/${encodeURIComponent(slug)}`, {
        method: "GET",
        auth: false,
        skipAuthRefresh: true,
        headers: bearerHeaders(bearerToken),
    });
}

// POST /api/s/{share_slug}/unlock
export function unlockSharedRoom(slug: string, body: UnlockRoomRequest) {
    return api.request<UnlockRoomResponse>(`/s/${encodeURIComponent(slug)}/unlock`, {
        method: "POST",
        body,
        auth: false,
        skipAuthRefresh: true,
    });
}

// GET /api/s/{share_slug}/comments
export function listSharedComments(
    slug: string,
    versionId?: string | null,
    bearerToken?: string | null
) {
    const query = versionId ? `?version_id=${encodeURIComponent(versionId)}` : "";
    return api.request<Comment[]>(`/s/${encodeURIComponent(slug)}/comments${query}`, {
        method: "GET",
        auth: false,
        skipAuthRefresh: true,
        headers: bearerHeaders(bearerToken),
    });
}

// POST /api/s/{share_slug}/comments
export function createSharedComment(
    slug: string,
    body: CreateCommentRequest,
    bearerToken?: string | null
) {
    return api.request<Comment>(`/s/${encodeURIComponent(slug)}/comments`, {
        method: "POST",
        body,
        auth: false,
        skipAuthRefresh: true,
        headers: bearerHeaders(bearerToken),
    });
}

// PATCH /api/rooms/{room_id}/comments/{comment_id}/status (владелец комнаты)
export function setCommentStatus(
    roomId: string,
    commentId: string,
    body: SetCommentStatusRequest
) {
    return api.request<Comment>(
        `/rooms/${encodeURIComponent(roomId)}/comments/${encodeURIComponent(commentId)}/status`,
        {
            method: "PATCH",
            body,
        }
    );
}

// DELETE /api/rooms/{room_id}/comments/{comment_id} (владелец или автор)
export function deleteComment(roomId: string, commentId: string) {
    return api.request<void>(
        `/rooms/${encodeURIComponent(roomId)}/comments/${encodeURIComponent(commentId)}`,
        {
            method: "DELETE",
        }
    );
}
