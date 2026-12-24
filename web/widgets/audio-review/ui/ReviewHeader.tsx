"use client";

// ReviewHeader — строка над волной. В одиночном режиме: селект версии и
// кнопка «Сравнить»; в сравнении: статичные плашки выбранной пары, ⇄ между
// ними и крестик снятия режима. Версии в плашках менять нельзя — только
// через модалку.

import { ArrowLeftRight, X } from "lucide-react";
import { cn } from "@/shared/lib/cn";
import { VERSIONS, usePlayerStore, type Slot } from "../usePlayerStore";
import { Tooltip } from "./Tooltip";

// SlotSelect — слот-селект: бейдж показывает букву выбранной в нём версии,
// звучащий (активный) слот подсвечен ярче. exclude убирает версию из
// списка (в модалке сравнения селекты скрывают версии друг друга).
function SlotSelect({
  slot,
  version,
  active,
  exclude,
  onChange,
}: {
  slot: Slot;
  version: number;
  active: boolean;
  exclude?: number;
  onChange: (version: number) => void;
}) {
  return (
    <div
      className={cn(
        "flex h-9 min-w-0 flex-1 items-center gap-1 rounded-lg border px-2.5 transition-colors",
        active
          ? "border-white/30 bg-white/[0.04] text-white"
          : "border-white/10 bg-panel text-zinc-400 opacity-75 hover:opacity-100",
      )}
    >
      <span className="font-mono text-[11px] font-medium text-zinc-400">{VERSIONS[version].letter}</span>
      <select
        value={version}
        onChange={(e) => onChange(Number(e.target.value))}
        aria-label={`Слот ${slot}`}
        className="h-full min-w-0 flex-1 bg-transparent text-xs text-ink outline-none"
      >
        {VERSIONS.map((v, i) =>
          i === exclude ? null : (
            <option key={v.label} value={i}>
              {v.label}
            </option>
          ),
        )}
      </select>
    </div>
  );
}

// SlotLocked — статичная плашка с версией: в режиме сравнения пара версий
// показывается над волной, но менять их там нельзя (только через модалку).
// Подсветка как у селектов: звучащая версия ярче, вторая приглушена.
function SlotLocked({ version, active }: { version: number; active: boolean }) {
  return (
    <div
      className={cn(
        "flex h-9 min-w-0 flex-1 items-center gap-1.5 rounded-lg border px-2.5",
        active
          ? "border-white/40 bg-white/[0.06] text-white"
          : "border-white/15 bg-panel text-zinc-300",
      )}
    >
      <span className="font-mono text-[11px] font-medium text-zinc-400">{VERSIONS[version].letter}</span>
      <span className={cn("min-w-0 flex-1 truncate text-xs", active ? "text-ink" : "text-zinc-300")}>
        {VERSIONS[version].label}
      </span>
    </div>
  );
}

export function ReviewHeader() {
  const isComparing = usePlayerStore((s) => s.isComparing);
  const slots = usePlayerStore((s) => s.slots);
  const sounding = usePlayerStore((s) => s.sounding);
  const setSlot = usePlayerStore((s) => s.setSlot);
  const toggleDeck = usePlayerStore((s) => s.toggleDeck);
  const openCompare = usePlayerStore((s) => s.openCompare);
  const closeCompare = usePlayerStore((s) => s.closeCompare);

  return (
    <div className="mt-5 flex items-center gap-2">
      {isComparing ? (
        <>
          <SlotLocked version={slots.A} active={sounding === "A"} />
          <Tooltip label="Переключить, какая версия звучит">
            <button
              type="button"
              onClick={toggleDeck}
              aria-label="Переключить A/B"
              className="hit-44 flex size-9 shrink-0 items-center justify-center rounded-lg bg-white/10 text-white transition-transform hover:bg-white/15 active:scale-[0.97]"
            >
              <ArrowLeftRight className="size-4" />
            </button>
          </Tooltip>
          <SlotLocked version={slots.B} active={sounding === "B"} />
          <Tooltip label="Закрыть сравнение" align="right">
            <button
              type="button"
              onClick={closeCompare}
              aria-label="Закрыть сравнение"
              className="hit-44 flex size-9 shrink-0 items-center justify-center rounded-lg text-zinc-400 transition-colors hover:bg-white/5 hover:text-white"
            >
              <X className="size-4" />
            </button>
          </Tooltip>
        </>
      ) : (
        <>
          <SlotSelect slot="A" version={slots.A} active={sounding === "A"} onChange={(v) => setSlot("A", v)} />
          <button
            type="button"
            onClick={openCompare}
            className="flex h-11 shrink-0 items-center gap-1.5 rounded-lg border border-white/10 bg-panel px-3 text-xs text-zinc-300 transition-colors hover:border-white/20 hover:text-white"
          >
            <ArrowLeftRight className="size-3.5 text-zinc-400" />
            <span>Сравнить</span>
          </button>
        </>
      )}
    </div>
  );
}
