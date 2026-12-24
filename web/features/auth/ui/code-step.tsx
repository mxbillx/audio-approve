"use client";

// CodeStep — шаг 2: 6 ячеек под код из письма. Проверка уходит автоматически
// при вводе 6-й цифры (см. useLoginFlow.onCode). Ниже — повторная отправка
// с таймером и возврат к почте.

import { ArrowLeft } from "lucide-react";
import { Button } from "@/shared/components/button";
import { CodeInput } from "@/shared/components/code-input";
import { ErrorNote } from "./error-note";

type Props = {
  email: string;
  code: string;
  pending: boolean;
  error: string | null;
  resendIn: number;
  onCode: (code: string) => void;
  onResend: () => void;
  onBack: () => void;
};

// mm:ss — таймер повторной отправки, моноширинный с tabular-nums.
function timer(seconds: number): string {
  const m = Math.floor(seconds / 60);
  const s = seconds % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export function CodeStep({ email, code, pending, error, resendIn, onCode, onResend, onBack }: Props) {
  const wrongCode = error !== null;

  return (
    <div className="flex flex-col gap-5">
      <CodeInput value={code} onChange={onCode} disabled={pending} invalid={wrongCode} autoFocus />

      {error && <ErrorNote text={error} />}

      {/* Пока идёт 60-секундная пауза между письмами, кнопка заблокирована,
          и отсчёт виден прямо на ней — случайные повторные клики исключены. */}
      <Button variant="ghost" size="sm" disabled={pending || resendIn > 0} onClick={onResend} className="w-full">
        {resendIn > 0 ? (
          <>
            Отправить код повторно
            <span className="font-mono text-faint tabular-nums">{timer(resendIn)}</span>
          </>
        ) : (
          "Отправить код повторно"
        )}
      </Button>

      <button
        type="button"
        onClick={onBack}
        disabled={pending}
        className="inline-flex items-center justify-center gap-2 text-sm text-muted transition-colors hover:text-ink disabled:opacity-40"
      >
        <ArrowLeft className="size-4" />
        Изменить почту <span className="text-faint">{email}</span>
      </button>
    </div>
  );
}
