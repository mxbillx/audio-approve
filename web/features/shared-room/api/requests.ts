import { api } from "@/shared/api/client";
import type { UnlockRoomRequest, UnlockRoomResponse, ViewRoomResponse } from "./contracts";

// GET /api/s/{share_slug}
// Приоритет авторизации:
// 1. Если передан guestToken (после unlock) — шлём его в Authorization: Bearer.
// 2. Иначе если пользователь залогинен — подставляем его access_token (чтобы владелец мог
//    открыть свою private или password-комнату без ввода пароля, т.к. ручка api.Optional).
export function getSharedRoom(slug: string, bearerToken?: string | null) {
    return api.request<ViewRoomResponse>(`/s/${encodeURIComponent(slug)}`, {
        method: "GET",
        auth: false,
        skipAuthRefresh: true,
        headers: bearerToken ? { Authorization: `Bearer ${bearerToken}` } : undefined,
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
