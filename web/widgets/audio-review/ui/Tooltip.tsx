"use client";

// Tooltip — тёмный стилизованный тултип вместо нативного title: появляется
// над кнопкой после короткой задержки, на тач-устройствах не мешает
// (hover-события там не приходят). align="right" — для кнопок у правого
// края: подсказка растёт влево и не обрезается экраном.

import type { ReactNode } from "react";
import { cn } from "@/shared/lib/cn";

export function Tooltip({
  label,
  align = "center",
  children,
}: {
  label: string;
  align?: "center" | "right";
  children: ReactNode;
}) {
  return (
    <span className="group/tip relative inline-flex">
      {children}
      <span
        role="tooltip"
        className={cn(
          "pointer-events-none absolute bottom-full z-50 mb-1.5 whitespace-nowrap rounded-md border border-white/10 bg-[#12151C] px-2 py-1 text-[11px] leading-none text-zinc-200 opacity-0 shadow-xl transition-opacity delay-150 duration-150 group-hover/tip:opacity-100",
          align === "center" ? "left-1/2 -translate-x-1/2" : "right-0",
        )}
      >
        {label}
      </span>
    </span>
  );
}
