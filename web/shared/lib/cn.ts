import { twMerge } from "tailwind-merge";

// Склеивает классы и снимает конфликты: побеждает последний, поэтому
// className компонента перебивает его базовые классы: cn("inline-flex", "hidden") → "hidden".
export function cn(...parts: ReadonlyArray<string | false | null | undefined>): string {
  return twMerge(parts.filter(Boolean).join(" "));
}
