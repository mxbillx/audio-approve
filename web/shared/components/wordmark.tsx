import { cn } from "@/shared/lib/cn";

// Wordmark — логотип: пять столбиков волны и название. compact прячет название
// на телефоне, оставляя только столбики.
export function Wordmark({ className, compact = false }: { className?: string; compact?: boolean }) {
  return (
    <span className={cn("inline-flex items-center gap-2.5", className)}>
      <span aria-hidden className="flex items-end gap-[3px]">
        {[10, 18, 26, 14, 20].map((height) => (
          <span key={height} className="w-[3px] rounded-full bg-accent" style={{ height }} />
        ))}
      </span>
      <span className={cn("font-display text-base font-medium tracking-tight", compact && "hidden sm:inline")}>
        AudioApprove
      </span>
    </span>
  );
}
