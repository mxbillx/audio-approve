const ROOM_ERROR_MESSAGES: Record<string, string> = {
    invalid_title: "Введите корректное название комнаты",
    invalid_room_id: "Некорректный идентификатор проекта",
    password_required: "Для комнаты с паролем нужно задать пароль",
    quota_exceeded: "Достигнут лимит комнат на текущем тарифе",
    room_limit_reached: "Достигнут лимит комнат на текущем тарифе",
    room_not_found: "Комната не найдена или была удалена",
    forbidden: "Нет доступа к этой комнате",
};

export function mapRoomError(err: unknown): string {
    if (err && typeof err === "object" && "code" in err && typeof err.code === "string") {
        return ROOM_ERROR_MESSAGES[err.code] ?? `Ошибка сервера (${err.code})`;
    }
    if (err instanceof Error && err.message) {
        return err.message;
    }
    return "Не удалось выполнить запрос. Попробуйте ещё раз.";
}