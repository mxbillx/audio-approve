// Запросы к сервису комнат. Все маршруты защищённые (auth: true по умолчанию в api.request).

import { api } from "@/shared/api/client";
import type { CreateRoomRequest, Room, RoomDetail, UpdateRoomRequest } from "./contracts";

export function listRooms() {
    return api.request<Room[]>("/rooms", { method: "GET" });
}

export function getRoom(roomId: string) {
    return api.request<RoomDetail>(`/rooms/${encodeURIComponent(roomId)}`, { method: "GET" });
}

export function createRoom(body: CreateRoomRequest) {
    return api.request<Room>("/rooms", { method: "POST", body });
}

export function updateRoom(roomId: string, body: UpdateRoomRequest) {
    return api.request<Room>(`/rooms/${encodeURIComponent(roomId)}`, { method: "PATCH", body });
}

export function deleteRoom(roomId: string) {
    return api.request<void>(`/rooms/${encodeURIComponent(roomId)}`, { method: "DELETE" });
}
