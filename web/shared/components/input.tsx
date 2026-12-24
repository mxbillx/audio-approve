"use client";

import { forwardRef, type InputHTMLAttributes, type ReactNode } from "react";
import { cn } from "@/shared/lib/cn";

type InputProps = InputHTMLAttributes<HTMLInputElement> & {
  label?: string;
  // error — текст ошибки под полем; поле получает aria-invalid.
  error?: string;
  // hint — подсказка под полем (когда нет ошибки).
  hint?: ReactNode;
};

// Input — поле формы «Студийного минимализма»: панель #14171D, граница 1px,
// фокус — индиго. Одна компонента для email и любых будущих полей.
export const Input = forwardRef<HTMLInputElement, InputProps>(function Input(
  { label, error, hint, className, id, ...props },
  ref,
) {
  const inputId = id ?? props.name;
  const hintId = hint ? `${inputId}-hint` : undefined;
  const errorId = error ? `${inputId}-error` : undefined;

  return (
    <div className={cn("flex flex-col gap-2", className)}>
      {label && (
        <label htmlFor={inputId} className="text-xs font-medium text-zinc-400">
          {label}
        </label>
      )}
      <input
        ref={ref}
        id={inputId}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : hintId}
        className={cn(
          "h-10 w-full rounded-lg border bg-bg px-3.5 text-sm text-ink placeholder:text-faint",
          "outline-none transition-colors focus:border-white/30",
          error ? "border-red-400/60" : "border-white/10 hover:border-white/20",
        )}
        {...props}
      />
      {error ? (
        <p id={errorId} role="alert" className="text-xs text-red-400">
          {error}
        </p>
      ) : hint ? (
        <p id={hintId} className="text-xs text-faint">
          {hint}
        </p>
      ) : null}
    </div>
  );
});
