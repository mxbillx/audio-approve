import { ApiError } from "@/shared/api/api-error";

const UNLOCK_ERROR_MESSAGES: Record<string, string> = {
    invalid_password: "Неверный пароль",
    room_not_found: "Комната не найдена или была удалена",
    room_frozen: "Комната заморожена",
};

const COMMENT_ERROR_MESSAGES: Record<string, string> = {
    invalid_body: "Текст комментария не может быть пустым или превышать 2000 символов",
    invalid_guest_name: "Укажите корректное имя (от 1 до 100 символов)",
    invalid_timestamp: "Некорректный таймкод комментария",
    invalid_parent_id: "Не удалось привязать ответ к комментарию",
    version_not_found: "Версия трека не найдена или была удалена",
    version_not_ready: "Трек ещё обрабатывается, комментирование пока недоступно",
    comment_not_found: "Комментарий не найден",
    invalid_status: "Недопустимый статус комментария",
    room_frozen: "Комната заморожена, новые комментарии недоступны",
};

export function mapUnlockError(err: unknown): string {
    if (err instanceof ApiError) {
        if (err.status === 429) {
            return err.retryAfter
                ? `Слишком много попыток. Попробуйте через ${err.retryAfter} сек.`
                : "Слишком много попыток. Попробуйте позже.";
        }
        if (err.code && UNLOCK_ERROR_MESSAGES[err.code]) {
            return UNLOCK_ERROR_MESSAGES[err.code];
        }
    }
    if (err instanceof Error && err.message) {
        return err.message;
    }
    return "Неверный пароль";
}

export function mapCommentError(err: unknown): string {
    if (err instanceof ApiError) {
        if (err.status === 429) {
            return err.retryAfter
                ? `Вы отправляете комментарии слишком часто. Подождите ${err.retryAfter} сек.`
                : "Слишком много комментариев. Попробуйте через минуту.";
        }
        if (err.code && COMMENT_ERROR_MESSAGES[err.code]) {
            return COMMENT_ERROR_MESSAGES[err.code];
        }
    }
    if (err instanceof Error && err.message) {
        return err.message;
    }
    return "Не удалось выполнить действие. Попробуйте ещё раз.";
}

export function mapSharedRoomLoadError(err: unknown): string {
    if (err instanceof Error && err.message) {
        return err.message;
    }
    return "Не удалось загрузить комнату";
}

