// Тексты ошибок на русском по машинным кодам бэкенда. Неизвестный код не
// показываем сырым — пользователь не должен видеть «internal».

import { ApiError } from "@/shared/api/api-error";

const MESSAGES: Record<string, string> = {
  invalid_email: "Похоже, в адресе опечатка. Проверьте почту и попробуйте ещё раз.",
  invalid_json: "Запрос ушёл в неверном формате. Обновите страницу и попробуйте снова.",
  invalid_code: "Неверный код. Проверьте письмо и попробуйте ещё раз.",
  code_exhausted: "Код недействителен, запросите новый.",
  cooldown: "Код уже отправлен на эту почту. Новое письмо можно запросить через минуту.",
  too_many_requests: "Слишком много попыток.",
  service_unavailable: "Не удалось отправить письмо. Попробуйте через пару минут.",
  user_blocked: "Этот аккаунт заблокирован. Напишите в поддержку.",
  unauthorized: "Сессия истекла. Войдите заново.",
  network: "Не получилось соединиться с сервером. Проверьте интернет и попробуйте снова.",
  unknown: "Что-то пошло не так. Попробуйте ещё раз.",
};

// errorMessage — человекочитаемый текст по ошибке. Срок из Retry-After
// превращаем в «Повторите через N мин.», кроме cooldown: его текст и так
// говорит про минуту (повтор был бы «через минуту. Повторите через 1 мин.»).
export function errorMessage(err: unknown): string {
  if (!(err instanceof ApiError)) return MESSAGES.unknown;
  const base = MESSAGES[err.code] ?? MESSAGES.unknown;
  if (err.retryAfter && err.code !== "cooldown") {
    return `${base} Повторите через ${Math.ceil(err.retryAfter / 60)} мин.`;
  }
  return base;
}
