"use client";

import { useId, useState, type InputHTMLAttributes } from "react";
import { Eye, EyeOff } from "lucide-react";

type Props = Omit<InputHTMLAttributes<HTMLInputElement>, "type"> & {
    label?: string;
    error?: string;
};

export function PasswordInput({ label, error, id, className = "", ...props }: Props) {
    const [visible, setVisible] = useState(false);
    const generatedId = useId();
    const inputId = id ?? generatedId;

    return (
        <div className="flex flex-col gap-1.5">
            {label && (
                <label htmlFor={inputId} className="text-[12px] font-medium text-faint">
                    {label}
                </label>
            )}
            <div className="relative">
                <input
                    id={inputId}
                    type={visible ? "text" : "password"}
                    className={`h-10 w-full rounded-[10px] border bg-bg pr-10 pl-3 text-[13px] text-ink placeholder:text-faint/55 transition-colors hover:border-faint/50 focus:outline-none disabled:opacity-50 ${error
                        ? "border-status-rejected-ink focus:border-status-rejected-ink"
                        : "border-line focus:border-ink"
                        } ${className}`}
                    {...props}
                />
                <button
                    type="button"
                    tabIndex={-1}
                    disabled={props.disabled}
                    onClick={() => setVisible((v) => !v)}
                    aria-label={visible ? "Скрыть пароль" : "Показать пароль"}
                    className="absolute inset-y-0 right-0 flex w-10 cursor-pointer items-center justify-center text-faint transition-colors hover:text-ink disabled:pointer-events-none disabled:opacity-40"
                >
                    {visible ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
                </button>
            </div>
            {error && (
                <p className="text-[11px] font-medium text-status-rejected-ink">{error}</p>
            )}
        </div>
    );
}
