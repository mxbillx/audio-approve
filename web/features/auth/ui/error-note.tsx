import { TriangleAlert } from "lucide-react";

// ErrorNote — компактная плашка ошибки сервера: тонкая, с мини-иконкой,
// не раздувает карточку. Текст приходит уже готовым (errors.ts).
export function ErrorNote({ text }: { text: string }) {
  return (
    <p
      role="alert"
      className="flex items-start gap-2 rounded-lg border border-red-500/20 bg-red-500/10 px-3 py-2 text-xs leading-relaxed text-red-400"
    >
      <TriangleAlert className="mt-0.5 size-3.5 shrink-0" />
      {text}
    </p>
  );
}
