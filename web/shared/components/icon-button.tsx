import type { ComponentProps } from "react";
import { cn } from "@/shared/lib/cn";

type IconButtonProps = ComponentProps<"button"> & {
  // label — название действия для скринридера и подсказки.
  label: string;
};

// IconButton — кнопка из одной иконки.
export function IconButton({ label, className, type = "button", ...props }: IconButtonProps) {
  return (
    <button
      type={type}
      aria-label={label}
      title={label}
      className={cn(
        "flex size-10 shrink-0 items-center justify-center rounded-full text-muted transition-colors",
        "outline-offset-2 outline-accent hover:text-ink focus-visible:outline-2 disabled:cursor-not-allowed disabled:opacity-40 disabled:hover:text-muted",
        className,
      )}
      {...props}
    />
  );
}
