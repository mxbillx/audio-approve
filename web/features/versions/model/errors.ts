import { ApiError } from "@/shared/api/api-error";


const VERSION_ERROR_MESSAGES: Record<string, string> = {
    room_frozen: "Комната заморожена по тарифу — загрузка недоступна.",
    invalid_file: "Неподдерживаемый формат файла. Загрузите WAV, FLAC, AIFF, MP3, M4A, OGG или AAC.",
    invalid_display_name: "Некорректное название версии.",
    upload_limit_reached: "Исчерпан лимит загрузок на бесплатном тарифе (максимум 6 загрузок).",
    file_too_large: "Файл превышает максимальный размер для вашего тарифа.",
    storage_limit_reached: "Недостаточно места в хранилище по вашему тарифу.",
    version_limit_reached: "В комнате достигнут максимум версий для вашего тарифа.",
    file_not_uploaded: "Файл не дошёл до хранилища. Попробуйте загрузить ещё раз.",
    version_not_found: "Версия трека не найдена.",
    invalid_version_number: "Недопустимый номер версии для вашего тарифа.",
    download_disabled: "Владелец запретил скачивание этой версии.",
    version_not_ready: "Версия ещё обрабатывается.",
};

export function mapVersionError(error: unknown): string {
    if (error instanceof ApiError && error.code && VERSION_ERROR_MESSAGES[error.code]) {
        return VERSION_ERROR_MESSAGES[error.code];
    }
    if (error instanceof Error && error.message === "network_error") {
        return "Ошибка сети при загрузке файла. Проверьте соединение.";
    }
    return "Не удалось выполнить операцию с версией. Попробуйте ещё раз.";
}
