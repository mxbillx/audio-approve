import type { ComponentProps } from "react";
import { cn } from "@/shared/lib/cn";

type IconButtonProps = ComponentProps<"button"> & {
  // label — название действия для скринридера и подсказки.
  label: string;
};

// IconButton — кнопка из одной иконки в тёплой палитре.
export function IconButton({ label, className, type = "button", ...props }: IconButtonProps) {
  return (
    <button
      type={type}
      aria-label={label}
      title={label}
      className={cn(
        "flex size-10 shrink-0 cursor-pointer items-center justify-center rounded-full text-faint transition-colors",
        "outline-offset-2 outline-ink/30 hover:bg-panel hover:text-ink focus-visible:outline-2 disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:bg-transparent disabled:hover:text-faint",
        className,
      )}
      {...props}
    />
  );
}
