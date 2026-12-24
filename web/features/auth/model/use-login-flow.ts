"use client";

// Логика экрана входа: шаг email → шаг кода. Один хук — компоненты остаются
// чистым видом. Код проверяется автоматически при вводе 6-й цифры.

import { useCallback, useEffect, useRef, useState } from "react";
import { ApiError } from "@/shared/api/api-error";
import { sendCode, verifyCode } from "../api/requests";
import { errorMessage } from "./errors";
import { signIn } from "./session";

export type Step = "email" | "code";

export function useLoginFlow() {
  const [step, setStep] = useState<Step>("email");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // resendAt — момент (ms), с которого снова можно просить письмо.
  const resendAt = useRef(0);

  // Отсчёт до повторной отправки: один интервал, пока отсчёт идёт.
  const [resendIn, setResendIn] = useState(0);
  const counting = resendIn > 0;
  useEffect(() => {
    if (!counting) return;
    const id = setInterval(() => setResendIn(Math.max(0, Math.ceil((resendAt.current - Date.now()) / 1000))), 250);
    return () => clearInterval(id);
  }, [counting]);

  // requestCode — шлёт письмо. Возвращает true, если письмо реально ушло.
  // cooldown — бэкенд отказал: на этот адрес уже недавно отправляли.
  const requestCode = useCallback(async (address: string) => {
    setPending(true);
    setError(null);
    try {
      const res = await sendCode({ email: address });
      resendAt.current = Date.now() + res.resend_after * 1000;
      setResendIn(res.resend_after);
      return true;
    } catch (err) {
      if (err instanceof ApiError && err.code === "cooldown" && err.retryAfter) {
        resendAt.current = Date.now() + err.retryAfter * 1000;
        setResendIn(err.retryAfter);
      }
      setError(errorMessage(err));
      return false;
    } finally {
      setPending(false);
    }
  }, []);

  const submitEmail = useCallback(async () => {
    setCode("");
    if (await requestCode(email.trim().toLowerCase())) setStep("code");
  }, [email, requestCode]);

  const resend = useCallback(async () => {
    await requestCode(email);
  }, [email, requestCode]);

  // onCode — каждая цифра; при 6-й автоматически проверяем.
  const onCode = useCallback(
    (next: string) => {
      setCode(next);
      setError(null);
      if (next.length !== 6) return;
      setPending(true);
      verifyCode({ email, code: next })
        .then(signIn)
        .catch((err: unknown) => {
          setError(errorMessage(err));
          // Попытки кончились, код аннулирован бэкендом: цифры в ячейках
          // мертвы — очищаем, чтобы новый код вводить с чистого листа.
          if (err instanceof ApiError && err.code === "code_exhausted") setCode("");
        })
        .finally(() => setPending(false));
    },
    [email],
  );
  const back = useCallback(() => {
    setStep("email");
    setCode("");
    setError(null);
  }, []);

  // Ввод в поле почты сбрасывает серверную ошибку (например, cooldown):
  // пользователь начал править — ошибка больше не актуальна.
  const setEmailAndClearError = useCallback((value: string) => {
    setEmail(value);
    setError(null);
  }, []);

  return {
    step,
    email,
    code,
    pending,
    error,
    resendIn,
    setEmail: setEmailAndClearError,
    submitEmail,
    setCode: onCode,
    resend,
    back,
  };
}
