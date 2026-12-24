// AudioEngine — весь Web Audio API демо-плеера в одном классе: контекст,
// master/deck-гейны, декодирование с кэшем, синхронный старт двух деков,
// нативный луп, часы позиции и rAF-тик. React ничего про аудио не знает —
// только зовёт методы синглтона audioEngine.

export type EngineGains = { A: number; B: number };

export type EngineStartOptions = {
  // стартовая позиция каретки (секунды).
  offset: number;
  // дорожки деков A и B (src из public/demo).
  srcA: string;
  srcB: string;
  // громкости каналов: слышимый дек — 1 или паритет LUFS, второй — 0.
  gains: EngineGains;
  // луп всего трека.
  loopTrack: boolean;
  // заявленная длительность трека (секунды) — граница «конец дорожки».
  duration: number;
  // тик позиции (каждый кадр, пока играет).
  onTick: (position: number) => void;
  // трек дошёл до конца (без лупа).
  onEnded: () => void;
};

// Кэш декодированных дорожек (src → Promise<AudioBuffer>): храним промис,
// чтобы prefetch и первый плей сходились в одну закачку, а не дублировались.
const bufferCache = new Map<string, Promise<AudioBuffer>>();

function loadBuffer(ctx: AudioContext, src: string): Promise<AudioBuffer> {
  const cached = bufferCache.get(src);
  if (cached) return cached;
  const promise = (async () => {
    const raw = await fetch(src).then((r) => r.arrayBuffer());
    return ctx.decodeAudioData(raw);
  })();
  bufferCache.set(src, promise);
  // упавший decode не кэшируем навсегда — следующая попытка начнёт заново
  promise.catch(() => {
    if (bufferCache.get(src) === promise) bufferCache.delete(src);
  });
  return promise;
}

export class AudioEngine {
  private ctx: AudioContext | null = null;
  private master: GainNode | null = null;
  private deckGains: Record<"A" | "B", GainNode | null> = { A: null, B: null };
  private sources: Record<"A" | "B", AudioBufferSourceNode | null> = { A: null, B: null };
  // Часы: линейная позиция = offset + (ctx.currentTime − startCtxTime).
  private startCtxTime = 0;
  private startOffset = 0;
  // Генерация старта: onended нод прошлой генерации игнорируется.
  private generation = 0;
  private raf: number | null = null;
  // Последняя позиция тика — источник истины для паузы и внешних ридов.
  private lastPosition = 0;
  private options: EngineStartOptions | null = null;

  // Создание графа: идемпотентно (повторный вызов ничего не делает).
  // Контекст стартует suspended и просыпается на первом плей (жест).
  init() {
    if (this.ctx) return;
    const ctx = new AudioContext();
    this.ctx = ctx;
    const master = ctx.createGain();
    master.gain.value = 0.7;
    master.connect(ctx.destination);
    const gainA = ctx.createGain();
    const gainB = ctx.createGain();
    gainA.gain.value = 1; // звучит слот A
    gainB.gain.value = 0;
    gainA.connect(master);
    gainB.connect(master);
    this.master = master;
    this.deckGains = { A: gainA, B: gainB };
  }

  // Prefetch дорожек после init: первый плей без задержки на декодирование.
  prefetch(srcs: string[]) {
    if (!this.ctx) return;
    for (const src of srcs) void loadBuffer(this.ctx, src);
  }

  async resume() {
    if (this.ctx && this.ctx.state === "suspended") await this.ctx.resume();
  }

  // Запуск обеих деков строго одновременно с одного offset (общий lookahead).
  // Громкости каналов выставляются под переданные gains; loopTrack лупит
  // весь трек нативно (без щелчка на стыке).
  async start(opts: EngineStartOptions) {
    this.init();
    const ctx = this.ctx;
    const gainA = this.deckGains.A;
    const gainB = this.deckGains.B;
    if (!ctx || !gainA || !gainB) return;
    this.stop();
    // моя генерация — ПОСЛЕ stop (он уже списал прошлые ноды); если во время
    // декода стартует кто-то ещё, его ++ перевыполнит проверку ниже
    const myGen = this.generation;
    const [bufA, bufB] = await Promise.all([loadBuffer(ctx, opts.srcA), loadBuffer(ctx, opts.srcB)]);
    if (myGen !== this.generation) return;
    const gen = ++this.generation;
    const mk = (buffer: AudioBuffer, gain: GainNode) => {
      const source = ctx.createBufferSource();
      source.buffer = buffer;
      if (opts.loopTrack) {
        source.loop = true;
        source.loopStart = 0;
        source.loopEnd = buffer.duration;
      }
      source.connect(gain);
      source.onended = () => {
        // конец дорожки: ноды прошлой генерации и луп молча игнорируются
        if (gen !== this.generation || opts.loopTrack) return;
        this.lastPosition = opts.duration;
        opts.onTick(opts.duration);
        const ended = opts.onEnded;
        this.stop();
        ended();
      };
      return source;
    };
    const a = mk(bufA, gainA);
    const b = mk(bufB, gainB);
    if (!a || !b) return;
    // громкости каналов — под переданные gains (паритет LUFS считает стор)
    gainA.gain.value = opts.gains.A;
    gainB.gain.value = opts.gains.B;
    const t = ctx.currentTime + 0.02; // общий lookahead: старт строго синхронный
    a.start(t, opts.offset);
    b.start(t, opts.offset);
    this.sources = { A: a, B: b };
    this.startCtxTime = t;
    this.startOffset = opts.offset;
    this.lastPosition = opts.offset;
    this.options = opts;
    this.tick();
  }

  // Стоп: onended нод обнуляем — намеренный stop не выглядит как «конец».
  stop() {
    this.generation += 1;
    if (this.raf !== null) {
      cancelAnimationFrame(this.raf);
      this.raf = null;
    }
    this.options = null;
    for (const source of [this.sources.A, this.sources.B]) {
      if (!source) continue;
      source.onended = null;
      try {
        source.stop();
      } catch {
        // ещё не запущена — не страшно
      }
      source.disconnect();
    }
    this.sources = { A: null, B: null };
  }

  // Громкости каналов: rampMs > 0 — микро-кроссфейд (переключение A/B),
  // 0 — мгновенно (рестарты и смена версии).
  setGains(gains: EngineGains, rampMs = 0) {
    const ctx = this.ctx;
    if (!ctx) return;
    const now = ctx.currentTime;
    for (const [deck, target] of [
      ["A", gains.A],
      ["B", gains.B],
    ] as const) {
      const gain = this.deckGains[deck];
      if (!gain) continue;
      if (rampMs > 0) {
        gain.gain.cancelScheduledValues(now);
        gain.gain.setValueAtTime(gain.gain.value, now);
        gain.gain.linearRampToValueAtTime(target, now + rampMs / 1000);
      } else {
        gain.gain.cancelScheduledValues(now);
        gain.gain.value = target;
      }
    }
  }

  setMaster(volume: number) {
    const ctx = this.ctx;
    const master = this.master;
    if (!ctx || !master) return;
    master.gain.setTargetAtTime(volume, ctx.currentTime, 0.01);
  }

  // Текущая позиция: обновляется тиком; безопасна и на паузе.
  position(): number {
    return this.lastPosition;
  }

  // rAF-тик: позиция по часам контекста; диапазонный луп и луп трека
  // заворачиваются той же формулой, что и нативный луп нод; конец — пауза
  // (страховка к onended).
  private tick = () => {
    const ctx = this.ctx;
    const opts = this.options;
    if (!ctx || !opts) return;
    const linear = this.startOffset + (ctx.currentTime - this.startCtxTime);
    let next = linear;
    if (opts.loopTrack && linear >= opts.duration) {
      next = linear % opts.duration;
    } else if (!opts.loopTrack && linear >= opts.duration) {
      next = opts.duration;
      this.lastPosition = next;
      opts.onTick(next);
      const ended = opts.onEnded;
      this.stop();
      ended();
      return;
    }
    this.lastPosition = next;
    opts.onTick(next);
    this.raf = requestAnimationFrame(this.tick);
  };
}

export const audioEngine = new AudioEngine();
