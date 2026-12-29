import type { ButtonHTMLAttributes } from "react";

type Variant = "primary" | "accent" | "ghost";
type Size = "sm" | "md";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
    variant?: Variant;
    size?: Size;
};

const VARIANT_CLASSES: Record<Variant, string> = {
    // Тёмная студийная кнопка в стиле плеера (#231F1C + #FFE1D0)
    primary: "bg-player text-player-text active:bg-player-input shadow-xs",
    // Акцентная персиково-терракотовая кнопка (#FFA77A + #291C16)
    accent: "bg-accent text-accent-ink active:opacity-90 shadow-xs",
    // Вторичная / призрачная кнопка на светлом фоне
    ghost: "bg-transparent text-ink active:bg-panel",
};

const SIZE_CLASSES: Record<Size, string> = {
    sm: "h-10 px-4 text-[13px] rounded-[10px]",
    md: "h-11 px-5 text-[14px] rounded-[12px]",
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
            className={`inline-flex items-center justify-center gap-2 font-sans font-semibold transition-all active:scale-[0.98] disabled:pointer-events-none disabled:opacity-45 ${VARIANT_CLASSES[variant]} ${SIZE_CLASSES[size]} ${className}`}
            {...props}
        />
    );
}
