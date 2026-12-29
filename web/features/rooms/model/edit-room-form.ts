import type { AccessMode, RoomDetail, UpdateRoomRequest } from "../api/contracts";

export function validateUpdateRoom(
    room: RoomDetail,
    title: string,
    accessMode: AccessMode,
    password: string
): { error: string } | { payload: UpdateRoomRequest } {
    const trimmed = title.trim();
    if (!trimmed) {
        return { error: "Введите название комнаты" };
    }
    if (accessMode === "password" && room.access_mode !== "password" && !password.trim()) {
        return { error: "Для режима «По паролю» нужно задать пароль" };
    }
    return {
        payload: {
            title: trimmed,
            access_mode: accessMode,
            ...(accessMode === "password" && password.trim() ? { password } : {}),
        },
    };
}
