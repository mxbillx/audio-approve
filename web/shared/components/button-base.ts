import { cn } from "@/shared/lib/cn";

export type ButtonVariant = "primary" | "accent" | "ghost";
export type ButtonSize = "md" | "sm";

const base =
  "inline-flex cursor-pointer items-center justify-center gap-2 whitespace-nowrap rounded-[10px] font-sans font-semibold text-sm transition-all outline-offset-2 outline-ink/30 focus-visible:outline-2 disabled:cursor-not-allowed disabled:opacity-45";

const variants: Record<ButtonVariant, string> = {
  // primary — тёмный студийный блок (#231F1C) с тёплым персиковым текстом (#FFE1D0)
  primary:
    "bg-player text-player-text shadow-xs hover:bg-player-input active:scale-[0.99] " +
    "disabled:bg-panel disabled:text-faint disabled:shadow-none",
  // accent — главный акцентный CTA лендинга (#FFA77A + #291C16)
  accent:
    "bg-accent text-accent-ink shadow-xs hover:opacity-90 active:scale-[0.99]",
  // ghost — деликатная кнопка на бумажном фоне с тонкой рамкой
  ghost:
    "border border-line bg-panel/60 text-ink hover:bg-panel active:scale-[0.99]",
};

const sizes: Record<ButtonSize, string> = {
  md: "h-11 px-5 text-[14px]",
  sm: "h-9 px-4 text-[13px]",
};

// buttonClasses — общий вид для кнопки и ссылки-кнопки.
export function buttonClasses(
  variant: ButtonVariant = "primary",
  size: ButtonSize = "md",
  className?: string,
) {
  return cn(base, variants[variant], sizes[size], className);
}
