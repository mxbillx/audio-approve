"use client";

import { useEffect, useRef, type ClipboardEvent, type KeyboardEvent } from "react";
import { cn } from "@/shared/lib/cn";

const DIGITS = 6;

type CodeInputProps = {
  value: string;
  onChange: (code: string) => void;
  // onComplete — код заполнен целиком (6 цифр).
  onComplete?: (code: string) => void;
  disabled?: boolean;
  invalid?: boolean;
  // autoFocus — поставить фокус на первую ячейку при появлении.
  autoFocus?: boolean;
};

// cells — код по ячейкам, всегда длины DIGITS.
function cells(code: string): string[] {
  const padded = code.slice(0, DIGITS).padEnd(DIGITS, " ");
  return Array.from({ length: DIGITS }, (_, i) => padded[i].trim());
}

export function CodeInput({ value, onChange, onComplete, disabled, invalid, autoFocus }: CodeInputProps) {
  const refs = useRef<(HTMLInputElement | null)[]>([]);
  const grid = cells(value);

  const focus = (index: number) => {
    const clamped = Math.max(0, Math.min(DIGITS - 1, index));
    refs.current[clamped]?.focus();
    refs.current[clamped]?.select();
  };

  // Пока ячейки disabled (идёт проверка кода), браузер сам снимает с них фокус.
  // Когда они снова доступны — возвращаем фокус, чтобы после ошибки можно было
  // сразу править код: на первую пустую ячейку, а если код полный — на последнюю.
  useEffect(() => {
    if (disabled) return;
    const firstEmpty = grid.findIndex((c) => !c);
    focus(firstEmpty === -1 ? DIGITS - 1 : firstEmpty);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [disabled]);

  const commit = (next: string[]) => {
    const code = next.join("");
    onChange(code);
    if (code.length === DIGITS && !code.includes(" ")) onComplete?.(code);
  };

  const handleInput = (index: number, raw: string) => {
    // В ячейку — только одна цифра. Всё, что вставили в одну ячейку (например
    // автозаполнение iOS), раскладываем с этой позиции.
    const digits = raw.replace(/\D/g, "");
    if (!digits) {
      commit(grid.map((c, i) => (i === index ? "" : c)));
      focus(index);
      return;
    }
    const next = [...grid];
    digits.split("").forEach((d, offset) => {
      if (index + offset < DIGITS) next[index + offset] = d;
    });
    commit(next);
    focus(Math.min(index + digits.length, DIGITS - 1));
  };

  const handleKeyDown = (index: number, e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Backspace") {
      e.preventDefault();
      const next = [...grid];
      if (grid[index]) {
        next[index] = "";
      } else if (index > 0) {
        next[index - 1] = "";
      }
      commit(next);
      focus(grid[index] ? index : index - 1);
      return;
    }
    if (e.key === "ArrowLeft") {
      e.preventDefault();
      focus(index - 1);
    } else if (e.key === "ArrowRight") {
      e.preventDefault();
      focus(index + 1);
    } else if (e.key === "Home") {
      e.preventDefault();
      focus(0);
    } else if (e.key === "End") {
      e.preventDefault();
      focus(DIGITS - 1);
    }
  };

  const handlePaste = (e: ClipboardEvent<HTMLInputElement>) => {
    e.preventDefault();
    const digits = e.clipboardData.getData("text").replace(/\D/g, "").slice(0, DIGITS);
    if (!digits) return;
    // Вставка всегда с первой пустой ячейки — даже если фокус стоял в конце:
    // так «123 456» из письма ложится ровно в свободные клетки.
    const start = grid.findIndex((c) => !c);
    const from = start === -1 ? 0 : start;
    const next = [...grid];
    digits.split("").forEach((d, i) => {
      if (from + i < DIGITS) next[from + i] = d;
    });
    commit(next);
    focus(from + digits.length >= DIGITS ? DIGITS - 1 : from + digits.length);
  };

  return (
    <div
      className={cn(
        "grid grid-cols-6 gap-2",
        invalid && "[&_[data-cell]:has(:focus)]:border-red-400/70",
      )}
      onPaste={handlePaste}
    >
      {grid.map((digit, i) => (
        <input
          key={i}
          ref={(el) => {
            refs.current[i] = el;
          }}
          data-cell
          type="text"
          inputMode="numeric"
          autoComplete="one-time-code"
          pattern="[0-9]*"
          maxLength={1}
          value={digit}
          disabled={disabled}
          aria-label={`Цифра ${i + 1}`}
          autoFocus={autoFocus && i === 0}
          onChange={(e) => handleInput(i, e.target.value)}
          onKeyDown={(e) => handleKeyDown(i, e)}
          onFocus={(e) => e.target.select()}
          className={cn(
            "h-14 w-full min-w-0 rounded-[10px] border bg-bg text-center font-mono text-2xl tabular-nums text-ink outline-none",
            "transition-colors focus:border-accent/70 focus:ring-2 focus:ring-accent/20",
            invalid ? "border-red-400/60" : "border-white/10 hover:border-white/20",
          )}
        />
      ))}
    </div>
  );
}
