import { cn } from "@/shared/lib/cn";

export type ButtonVariant = "primary" | "ghost";
export type ButtonSize = "md" | "sm";

const base =
  "inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-lg font-medium text-sm transition outline-offset-2 outline-white/40 focus-visible:outline-2 disabled:cursor-not-allowed disabled:opacity-40";

const variants: Record<ButtonVariant, string> = {
  // primary — строгий белый монохром (Vercel/Linear), единый для лендинга и форм.
  primary:
    "bg-white text-[#0B0D10] hover:bg-zinc-200 active:scale-[0.99] " +
    "disabled:opacity-100 disabled:bg-white/10 disabled:text-zinc-500 disabled:hover:bg-white/10",
  ghost: "border border-white/15 bg-white/[0.04] text-ink hover:bg-white/[0.08] disabled:hover:bg-white/[0.04]",
};

const sizes: Record<ButtonSize, string> = {
  md: "h-10 px-5",
  sm: "h-10 px-4",
};

// buttonClasses — общий вид для кнопки и ссылки-кнопки.
export function buttonClasses(variant: ButtonVariant = "primary", size: ButtonSize = "md", className?: string) {
  return cn(base, variants[variant], sizes[size], className);
}
