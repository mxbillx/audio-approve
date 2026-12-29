import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { SendCodeRequest, VerifyCodeRequest } from "./contracts";
import { logout, me, refresh, sendCode, verifyCode } from "./requests";

export const authKeys = {
    all: ["auth"] as const,
    me: () => [...authKeys.all, "me"] as const,
};

// Текущий авторизованный пользователь (enabled можно выключать, пока нет access_token)
export function useMeQuery(enabled = true) {
    return useQuery({
        queryKey: authKeys.me(),
        queryFn: me,
        enabled,
        retry: false,
        staleTime: 5 * 60 * 1000, // 5 минут не дёргаем /auth/me без необходимости
    });
}

// Отправка 6-значного кода на email
export function useSendCodeMutation() {
    return useMutation({
        mutationFn: (body: SendCodeRequest) => sendCode(body),
    });
}

// Проверка кода и получение access_token
export function useVerifyCodeMutation() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: (body: VerifyCodeRequest) => verifyCode(body),
        onSuccess: () => {
            // После сохранения access_token в клиент можно сразу подтянуть /auth/me
            void queryClient.invalidateQueries({ queryKey: authKeys.me() });
        },
    });
}

// Ручное обновление access_token через refresh-cookie (если нужно при старте приложения)
export function useRefreshMutation() {
    return useMutation({
        mutationFn: refresh,
    });
}

// Выход из аккаунта: отзываем сессию и полностью чистим кэш пользователя и комнат
export function useLogoutMutation() {
    const queryClient = useQueryClient();

    return useMutation({
        mutationFn: logout,
        onSettled: () => {
            queryClient.removeQueries({ queryKey: authKeys.all });
            queryClient.removeQueries({ queryKey: ["rooms"] });
        },
    });
}
