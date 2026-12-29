"use client";

import { useRef, type ClipboardEvent, type KeyboardEvent } from "react";

type Props = {
    value: string;
    onChange: (code: string) => void;
    disabled?: boolean;
    invalid?: boolean;
    autoFocus?: boolean;
    length?: number;
};

export function CodeInput({
    value,
    onChange,
    disabled = false,
    invalid = false,
    autoFocus = false,
    length = 6,
}: Props) {
    const refs = useRef<Array<HTMLInputElement | null>>([]);
    const digits = Array.from({ length }, (_, i) => value[i] ?? "");

    const focusAt = (index: number) => {
        const clamped = Math.max(0, Math.min(length - 1, index));
        refs.current[clamped]?.focus();
    };

    const handleChange = (index: number, raw: string) => {
        const clean = raw.replace(/\D/g, "");
        if (!clean) return;

        const nextChars = [...digits];
        // Поддержка вставки нескольких цифр или автозаполнения из SMS/почты
        for (let offset = 0; offset < clean.length && index + offset < length; offset++) {
            nextChars[index + offset] = clean[offset];
        }
        const nextValue = nextChars.join("");
        onChange(nextValue);
        focusAt(index + clean.length);
    };

    const handleKeyDown = (index: number, e: KeyboardEvent<HTMLInputElement>) => {
        if (e.key === "Backspace") {
            e.preventDefault();
            const nextChars = [...digits];
            if (nextChars[index]) {
                nextChars[index] = "";
                onChange(nextChars.join(""));
            } else if (index > 0) {
                nextChars[index - 1] = "";
                onChange(nextChars.join(""));
                focusAt(index - 1);
            }
        } else if (e.key === "ArrowLeft") {
            focusAt(index - 1);
        } else if (e.key === "ArrowRight") {
            focusAt(index + 1);
        }
    };

    const handlePaste = (e: ClipboardEvent<HTMLInputElement>) => {
        e.preventDefault();
        const pasted = e.clipboardData.getData("text").replace(/\D/g, "").slice(0, length);
        if (!pasted) return;
        onChange(pasted);
        focusAt(pasted.length);
    };

    return (
        <div className="flex items-center justify-between gap-2">
            {digits.map((digit, index) => (
                <input
                    key={index}
                    ref={(el) => {
                        refs.current[index] = el;
                    }}
                    type="text"
                    inputMode="numeric"
                    autoComplete={index === 0 ? "one-time-code" : "off"}
                    maxLength={length}
                    value={digit}
                    autoFocus={autoFocus && index === 0}
                    disabled={disabled}
                    onChange={(e) => handleChange(index, e.target.value)}
                    onKeyDown={(e) => handleKeyDown(index, e)}
                    onPaste={handlePaste}
                    onFocus={(e) => e.currentTarget.select()}
                    className={`h-12 w-full rounded-[10px] border bg-bg text-center font-sans text-[18px] font-bold tabular-nums text-ink transition-colors focus:outline-none disabled:opacity-50 ${invalid
                        ? "border-status-rejected-ink text-status-rejected-ink"
                        : digit
                            ? "border-ink"
                            : "border-line focus:border-ink"
                        }`}
                />
            ))}
        </div>
    );
}
