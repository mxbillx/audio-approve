import type { AccessMode, CreateRoomRequest } from "../api/contracts";

export const ACCESS_OPTIONS: Array<{ value: AccessMode; title: string; hint: string }> = [
    { value: "public", title: "Публичная", hint: "Доступна всем по прямой ссылке" },
    { value: "password", title: "По паролю", hint: "Гости вводят пароль перед прослушиванием" },
    { value: "private", title: "Приватная", hint: "Видна только вам" },
];

export function validateCreateRoom(
    title: string,
    accessMode: AccessMode,
    password: string
): { error: string } | { payload: CreateRoomRequest } {
    const trimmedTitle = title.trim();
    if (!trimmedTitle) {
        return { error: "Укажите название комнаты" };
    }
    if (accessMode === "password" && !password.trim()) {
        return { error: "Введите пароль для комнаты" };
    }
    return {
        payload: {
            title: trimmedTitle,
            access_mode: accessMode,
            ...(accessMode === "password" ? { password } : {}),
        },
    };
}
