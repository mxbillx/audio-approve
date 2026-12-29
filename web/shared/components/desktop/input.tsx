import { useId, type InputHTMLAttributes } from "react";

type Props = InputHTMLAttributes<HTMLInputElement> & {
    label?: string;
    error?: string;
};

export function Input({ label, error, id, className = "", ...props }: Props) {
    const generatedId = useId();
    const inputId = id ?? generatedId;

    return (
        <div className="flex flex-col gap-1.5">
            {label && (
                <label htmlFor={inputId} className="text-[12px] font-medium text-faint">
                    {label}
                </label>
            )}
            <input
                id={inputId}
                className={`h-10 w-full rounded-[10px] border bg-bg px-3 text-[13px] text-ink placeholder:text-faint/55 transition-colors hover:border-faint/50 focus:outline-none disabled:opacity-50 ${error
                    ? "border-status-rejected-ink focus:border-status-rejected-ink"
                    : "border-line focus:border-ink"
                    } ${className}`}
                {...props}
            />
            {error && (
                <p className="text-[11px] font-medium text-status-rejected-ink">{error}</p>
            )}
        </div>
    );
}
