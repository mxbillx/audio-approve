import type { ReactNode } from "react";
import { cn } from "@/shared/lib/cn";

type ContainerProps = {
  className?: string;
  children: ReactNode;
};

// Container — общая ширина контента и боковые отступы у всех секций.
export function Container({ className, children }: ContainerProps) {
  return <div className={cn("mx-auto w-full max-w-[1160px] px-5 sm:px-6", className)}>{children}</div>;
}
