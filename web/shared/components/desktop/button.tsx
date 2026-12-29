import type { ButtonHTMLAttributes } from "react";

type Variant = "primary" | "accent" | "ghost";
type Size = "sm" | "md";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
    variant?: Variant;
    size?: Size;
};

const VARIANT_CLASSES: Record<Variant, string> = {
    // Тёмная студийная кнопка (#231F1C + #FFE1D0)
    primary:
        "bg-player text-player-text hover:bg-player-input active:translate-y-px shadow-xs",
    // Акцентная персиково-терракотовая кнопка (#FFA77A + #291C16)
    accent:
        "bg-accent text-accent-ink hover:opacity-90 active:translate-y-px shadow-xs",
    // Прозрачная кнопка
    ghost:
        "bg-transparent text-ink hover:bg-panel active:bg-panel-active/50",
};

const SIZE_CLASSES: Record<Size, string> = {
    sm: "h-9 px-3.5 text-[13px] rounded-[9px]",
    md: "h-10 px-4 text-[13px] rounded-[10px]",
};

export function Button({
    variant = "primary",
    size = "md",
    className = "",
    type = "button",
    ...props
}: Props) {
    return (
        <button
            type={type}
            className={`inline-flex cursor-pointer items-center justify-center gap-2 font-sans font-semibold transition-all focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ink/20 disabled:pointer-events-none disabled:opacity-45 ${VARIANT_CLASSES[variant]} ${SIZE_CLASSES[size]} ${className}`}
            {...props}
        />
    );
}
