"use client";

// EmailStep — шаг 1: ввод почты. Состояние принадлежит useLoginFlow
// (компонент управляемый), локально — только ошибка фронтовой валидации.
//
// Когда показывается ошибка: только после отправки формы (Enter / кнопка).
// Ни blur, ни ввод сами по себе ошибку не вызывают; после ошибки любой ввод
// её сбрасывает — пользователь сразу видит, что правка сработала.

import { useState, type FormEvent } from "react";
import { Button } from "@/shared/components/button";
import { Input } from "@/shared/components/input";
import { ErrorNote } from "./error-note";

type Props = {
  email: string;
  pending: boolean;
  // serverError — текст ошибки от бэкенда (уже на русском).
  serverError: string | null;
  onChange: (email: string) => void;
  onSubmit: () => void;
};

// Проверка та же по духу, что на бэке (NormalizeEmail): непусто и похоже на адрес.
function validate(value: string): string | null {
  if (!value.trim()) return "Введите почту — на неё придёт код входа.";
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())) return "Похоже, в адресе опечатка. Проверьте почту.";
  return null;
}

export function EmailStep({ email, pending, serverError, onChange, onSubmit }: Props) {
  // Ошибка валидации живёт локально и ставится только при отправке формы.
  const [validationError, setValidationError] = useState<string | null>(null);

  const handleChange = (value: string) => {
    // Ввод после ошибки сбрасывает её (и фронтовую, и серверную — через хук).
    setValidationError(null);
    onChange(value);
  };

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    const problem = validate(email);
    if (problem) {
      setValidationError(problem);
      return;
    }
    onSubmit();
  };

  return (
    <form onSubmit={handleSubmit} noValidate className="flex flex-col gap-4">
      <Input
        type="email"
        name="email"
        label="Почта"
        placeholder="you@studio.ru"
        autoComplete="email"
        autoFocus
        value={email}
        onChange={(e) => handleChange(e.target.value)}
        disabled={pending}
        error={validationError ?? undefined}
      />
      {serverError && <ErrorNote text={serverError} />}
      {/* Кнопка не блокируется по пустому полю: пустой адрес ловит валидация при
          отправке и объясняет, что не так. Немая заблокированная кнопка хуже. */}
      <Button type="submit" size="sm" disabled={pending} className="w-full">
        {pending ? "Отправляем…" : "Получить код"}
      </Button>
    </form>
  );
}
