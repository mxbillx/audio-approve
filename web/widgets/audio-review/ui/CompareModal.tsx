"use client";

// CompareModal — модалка выбора пары для сравнения: только выбор, применение
// по кнопке «Сравнить». Селекты скрывают версию друг друга — одинаковых не
// бывает. Esc, оверлей и крестик закрывают без применения.

import { useEffect } from "react";
import { X } from "lucide-react";
import { usePlayerStore, VERSIONS } from "../usePlayerStore";

export function CompareModal() {
  const isOpen = usePlayerStore((s) => s.isCompareOpen);
  const pick = usePlayerStore((s) => s.pick);
  const setPick = usePlayerStore((s) => s.setPick);
  const acceptCompare = usePlayerStore((s) => s.acceptCompare);
  const cancelCompare = usePlayerStore((s) => s.cancelCompare);

  // Esc закрывает модалку выбора без применения пары.
  useEffect(() => {
    if (!isOpen) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") cancelCompare();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [isOpen, cancelCompare]);

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4" onClick={cancelCompare}>
      <div
        className="w-full max-w-sm rounded-2xl border border-white/10 bg-panel p-5 shadow-2xl"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between">
          <p className="font-mono text-xs text-zinc-500">Сравнение версий</p>
          <button
            type="button"
            onClick={cancelCompare}
            aria-label="Закрыть"
            className="flex size-8 items-center justify-center rounded-lg text-zinc-500 transition-colors hover:bg-white/5 hover:text-zinc-300"
          >
            <X className="size-4" />
          </button>
        </div>

        {/* Слоты: селекты скрывают версию друг друга — одинаковых не бывает. */}
        <div className="mt-4 flex items-center gap-2">
          <div className="flex h-9 min-w-0 flex-1 items-center gap-1 rounded-lg border border-white/10 bg-panel px-2.5">
            <span className="font-mono text-[11px] font-medium text-zinc-400">{VERSIONS[pick.a].letter}</span>
            <select
              value={pick.a}
              onChange={(e) => setPick({ ...pick, a: Number(e.target.value) })}
              aria-label="Слот A"
              className="h-full min-w-0 flex-1 bg-transparent text-xs text-ink outline-none"
            >
              {VERSIONS.map((v, i) =>
                i === pick.b ? null : (
                  <option key={v.label} value={i}>
                    {v.label}
                  </option>
                ),
              )}
            </select>
          </div>
          <div className="flex h-9 min-w-0 flex-1 items-center gap-1 rounded-lg border border-white/10 bg-panel px-2.5">
            <span className="font-mono text-[11px] font-medium text-zinc-400">{VERSIONS[pick.b].letter}</span>
            <select
              value={pick.b}
              onChange={(e) => setPick({ ...pick, b: Number(e.target.value) })}
              aria-label="Слот B"
              className="h-full min-w-0 flex-1 bg-transparent text-xs text-ink outline-none"
            >
              {VERSIONS.map((v, i) =>
                i === pick.a ? null : (
                  <option key={v.label} value={i}>
                    {v.label}
                  </option>
                ),
              )}
            </select>
          </div>
        </div>

        <p className="mt-3 text-xs leading-relaxed text-zinc-500">
          Громкость версий будет выровнена по LUFS — сравнивается баланс, а не громкость.
        </p>

        <button
          type="button"
          onClick={acceptCompare}
          className="mt-4 h-9 w-full rounded-lg bg-white text-xs font-medium text-[#0B0D10] transition-colors hover:bg-zinc-200"
        >
          Сравнить
        </button>
      </div>
    </div>
  );
}
