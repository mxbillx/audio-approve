import type { LucideIcon } from "lucide-react";
import { cn } from "@/shared/lib/cn";

type BadgeProps = {
  Icon?: LucideIcon;
  className?: string;
  children: string;
};

// Badge — маленькая метка с иконкой: способ доступа, запрет на скачивание.
export function Badge({ Icon, className, children }: BadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1.5 whitespace-nowrap rounded-full border border-white/10 px-2.5 py-1 font-mono text-xs text-muted",
        className,
      )}
    >
      {Icon && <Icon className="size-3.5" />}
      {children}
    </span>
  );
}
