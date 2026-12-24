// usePlayerStore — всё состояние демо-плеера и экшены над ним (zustand).
// Данные демо (версии, правки) и паритет LUFS живут здесь же; аудио
// целиком в audioEngine.ts — стор только решает «что и с какими гейнами
// запустить». Комментарии выпилены из UI: остался только BASE_NOTES —
// по нему расставлены невидимые хит-зоны перемотки на волне.

import { create } from "zustand";
import { audioEngine } from "./audioEngine";

export const DURATION_S = 35; // 00:35 — длительность демо-нарезки
export const INITIAL_S = 0; // стартовая позиция каретки — начало трека

// Сохранённая громкость демо-плеера: при следующем открытии страницы звук
// сразу на комфортном уровне.
export const VOLUME_KEY = "audio-approve:volume";

export type StackVersion = { letter: string; label: string; lufs: string; lufsDb: number; src: string };

// Буква навсегда привязана к версии: Demo = v1, Mix = v2, Master = v3.
// src — реальная 35-секундная нарезка kulakovka lo-fi (v1 приглушённые
// верха; v2 — гул 210 Гц и глухой верх на 20–28 с; v3 — яркий мастер).
// lufsDb — числовой двойник lufs: для паритета громкости в сравнении.
export const VERSIONS: StackVersion[] = [
  { letter: "v1", label: "Demo", lufs: "−18.5", lufsDb: -18.5, src: "/demo/v1-demo.m4a" },
  { letter: "v3", label: "Master", lufs: "−13.5", lufsDb: -13.5, src: "/demo/v3-master.m4a" },

  { letter: "v2", label: "Mix", lufs: "−17.5", lufsDb: -17.5, src: "/demo/v2-mix.m4a" },
];

// format — секунды в ММ:СС, без миллисекунд.
export function format(seconds: number): string {
  const s = Math.round(seconds);
  const minutes = Math.floor(s / 60);
  const rest = s % 60;
  return `${String(minutes).padStart(2, "0")}:${String(rest).padStart(2, "0")}`;
}

export type Slot = "A" | "B";

type PlayerState = {
  // Два слота-дека и то, какой из них звучит сейчас.
  slots: Record<Slot, number>;
  sounding: Slot;
  // Режим сравнения (плашки над волной) и модалка выбора пары.
  isComparing: boolean;
  isCompareOpen: boolean;
  pick: { a: number; b: number };
  // Транспорт.
  isPlaying: boolean;
  currentTime: number;
  duration: number;
  volume: number;
  isMuted: boolean;
  // Перетаскивание каретки: часы движка не перебивают позицию.
  isDragging: boolean;

  // Транспорт и звук.
  initAudio: () => void;
  startSources: (offset: number) => Promise<void>;
  resetTrack: () => void;
  togglePlay: () => void;
  pausePlayback: () => void;
  seek: (seconds: number) => void;
  setDragging: (dragging: boolean) => void;
  dragTo: (seconds: number) => void;
  restartAtCurrent: () => void;
  setVolume: (volume: number) => void;
  toggleMute: () => void;
  // Восстановление громкости из localStorage (на монтировании).
  restoreVolume: () => void;
  // Слоты, сравнение и деки.
  setSlot: (slot: Slot, version: number) => void;
  toggleDeck: () => void;
  openCompare: () => void;
  setPick: (pick: { a: number; b: number }) => void;
  acceptCompare: () => void;
  cancelCompare: () => void;
  closeCompare: () => void;
};

// Громкость дека: слышимый — 1, второй — 0; в сравнении слышимый
// приглушается до паритета LUFS (громкую прижимаем к тихой, без буста).
function deckGain(deck: Slot, s: { slots: Record<Slot, number>; sounding: Slot; isComparing: boolean }): number {
  const audible = s.sounding === deck ? 1 : 0;
  if (!s.isComparing) return audible;
  const mine = VERSIONS[s.slots[deck]].lufsDb;
  const other = VERSIONS[s.slots[deck === "A" ? "B" : "A"]].lufsDb;
  return audible * Math.min(1, Math.pow(10, (Math.min(mine, other) - mine) / 20));
}

const clamp = (seconds: number) => Math.min(DURATION_S, Math.max(0, seconds));

export const usePlayerStore = create<PlayerState>((set, get) => ({
  slots: { A: 2, B: 1 }, // Master и Mix
  sounding: "A",
  isComparing: false,
  isCompareOpen: false,
  pick: { a: 2, b: 1 },
  isPlaying: false,
  currentTime: INITIAL_S,
  duration: DURATION_S,
  volume: 0.7,
  isMuted: false,
  isDragging: false,

  initAudio: () => {
    audioEngine.init();
    audioEngine.prefetch(VERSIONS.map((v) => v.src));
  },

  // Старт нод с текущими слотами/лупами/гейнами. Общая точка входа для
  // плей, перемотки во время игры, лупов и рестартов.
  startSources: async (offset: number) => {
    const s = get();
    await audioEngine.start({
      offset,
      srcA: VERSIONS[0].src,
      srcB: VERSIONS[0].src,
      gains: { A: deckGain("A", s), B: deckGain("B", s) },
      loopTrack: true, // луп трека — всегда, без иконки и переключателя
      duration: s.duration,
      onTick: (position) => {
        // Пока каретку тащат мышью/пальцем, часы движка её не перебивают.
        if (!get().isDragging) set({ currentTime: Math.min(position, get().duration) });
      },
      onEnded: () => {
        audioEngine.stop();
        set({ isPlaying: false, currentTime: get().duration });
      },
    });
    // Движок создаётся с дефолтной громкостью — при каждом старте
    // накладываем сохранённую (restoreVolume мог случиться до init).
    audioEngine.setMaster(s.isMuted ? 0 : s.volume);
    set({ isPlaying: true });
  },

  pausePlayback: () => {
    const pos = audioEngine.position();
    audioEngine.stop();
    set({ isPlaying: false, currentTime: Math.min(pos, get().duration) });
  },

  togglePlay: async () => {
    const s = get();
    if (s.isPlaying) {
      get().pausePlayback();
      return;
    }
    await audioEngine.resume();
    // доиграло до конца — плей сначала; старт всегда от позиции каретки.
    const from = s.currentTime >= s.duration ? 0 : s.currentTime;
    await get().startSources(from);
  },

  seek: (seconds) => {
    const clamped = clamp(seconds);
    set({ currentTime: clamped });
    if (get().isPlaying) void get().startSources(clamped);
  },

  // Перетаскивание каретки: во время драга двигается только позиция,
  // рестарт нод — один раз на pointerUp (restartAtCurrent).
  setDragging: (dragging) => set({ isDragging: dragging }),

  dragTo: (seconds) => {
    const clamped = clamp(seconds);
    set({ currentTime: clamped });
  },

  restartAtCurrent: () => {
    if (get().isPlaying) void get().startSources(get().currentTime);
  },

  setVolume: (volume) => {
    set({ volume, isMuted: false });
    audioEngine.setMaster(volume);
    try {
      localStorage.setItem(VOLUME_KEY, String(volume));
    } catch {
      // нет доступа к localStorage (приватный режим) — просто не сохраняем
    }
  },

  toggleMute: () => {
    const isMuted = !get().isMuted;
    set({ isMuted });
    audioEngine.setMaster(isMuted ? 0 : get().volume);
  },

  // Восстановление громкости из localStorage — на монтировании страницы,
  // до первого плея (движок мог ещё не создаться: setMaster молчит, а
  // сохранённое значение применит startSources).
  restoreVolume: () => {
    try {
      const raw = localStorage.getItem(VOLUME_KEY);
      if (!raw) return;
      const saved = Number(raw);
      if (Number.isNaN(saved)) return;
      const clamped = Math.min(1, Math.max(0, saved));
      set({ volume: clamped });
      audioEngine.setMaster(clamped);
    } catch {
      // нет доступа к localStorage — остаёмся на дефолте
    }
  },

  // Смена версии на карточке (одиночный режим): звучащий слот начинает
  // новую дорожку (пауза и каретка в начало). Если версия уже стоит в
  // другом слоте — слоты меняются местами: одинаковых волн не бывает.
  setSlot: (slot, version) => {
    const s = get();
    const other: Slot = slot === "A" ? "B" : "A";
    if (slot === s.sounding) get().resetTrack();
    set({
      slots:
        s.slots[other] === version
          ? ({ [slot]: version, [other]: s.slots[slot] } as Record<Slot, number>)
          : { ...s.slots, [slot]: version },
    });
  },

  resetTrack: () => {
    audioEngine.stop();
    set({ isPlaying: false, currentTime: 0 });
  },

  // ⇄ в сравнении: подсветка и волна уезжают на другой дек, версии и
  // позиция не трогаются, звук — кроссфейд 15 мс без рестарта.
  toggleDeck: () => {
    const s = get();
    const next: Slot = s.sounding === "A" ? "B" : "A";
    set({ sounding: next });
    audioEngine.setGains({ A: deckGain("A", get()), B: deckGain("B", get()) }, 15);
  },

  // Открытие модалки-выбора: основной плеер — на паузу, позиция остаётся.
  // Пара по умолчанию — две самые свежие версии: A — последняя, B —
  // предпоследняя (звучать по умолчанию начинает A).
  openCompare: () => {
    if (get().isPlaying) get().pausePlayback();
    set({ pick: { a: VERSIONS.length - 1, b: VERSIONS.length - 2 }, isCompareOpen: true });
  },

  setPick: (pick) => set({ pick }),

  // «Сравнить» в модалке: применяем пару и включаем сравнение.
  acceptCompare: () => {
    const { pick } = get();
    set({ slots: { A: pick.a, B: pick.b }, sounding: "A", isComparing: true, isCompareOpen: false });
  },

  cancelCompare: () => set({ isCompareOpen: false }),

  // Выход по крестику: стоп звука, АКТИВНАЯ версия становится основной
  // (переезжает в слот A, вторая — в скрытый B).
  closeCompare: () => {
    audioEngine.stop();
    const s = get();
    set({
      isPlaying: false,
      slots: s.sounding === "B" ? { A: s.slots.B, B: s.slots.A } : s.slots,
      sounding: "A",
      isComparing: false,
    });
  },
}));

// Ре-экспорт типа стора для селекторов компонентов.
export type PlayerStore = ReturnType<typeof usePlayerStore.getState>;
