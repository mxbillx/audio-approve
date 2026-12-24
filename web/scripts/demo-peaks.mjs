import { readFileSync, writeFileSync } from "node:fs";

const TRACKS = [
  { pcm: "v1-demo.pcm", label: "v1 Demo" },
  { pcm: "v2-mix.pcm", label: "v2 Mix" },
  { pcm: "v3-master.pcm", label: "v3 Master" },
];
const PCM_DIR = "/tmp/demo-pcm";
const PEAKS_PER_S = 40;
const SAMPLE_RATE = 48000;
const HEADROOM = 1.15; // единый запас для всех версий под inter-sample peaks AAC (~ +1.2 dBFS)

const arrays = TRACKS.map(({ pcm, label }) => {
  const buf = readFileSync(`${PCM_DIR}/${pcm}`);
  const total = buf.length / 4; // float32
  const view = new DataView(buf.buffer, buf.byteOffset, buf.byteLength);
  const buckets = Math.round((total / SAMPLE_RATE) * PEAKS_PER_S);
  const peaks = new Float64Array(buckets);
  const perBucket = total / buckets;

  for (let b = 0; b < buckets; b++) {
    const from = Math.floor(b * perBucket);
    const to = Math.min(total, Math.floor((b + 1) * perBucket));
    let max = 0;
    for (let i = from; i < to; i++) {
      const v = Math.abs(view.getFloat32(i * 4, true));
      if (v > max) max = v;
    }
    peaks[b] = max;
  }

  const globalMax = Math.max(...peaks);
  // Линейная амплитуда по единой шкале (без per-track нормализации)
  const points = Array.from(peaks, (p) =>
    Number(Math.min(1, p / HEADROOM)).toFixed(3)
  );
  console.log(`${label}: ${buckets} точек, глобальный максимум ${globalMax.toFixed(4)}`);
  return `  // ${label}\n  [${points.join(",")}]`;
});

writeFileSync(
  new URL("../widgets/audio-review/demo-peaks.ts", import.meta.url),
  `// Пики реальных демо-дорожек из public/demo/*.m4a: ${PEAKS_PER_S} пиков на\n` +
  `// секунду (1400 бакетов на 35 с) по max(abs(sample)) монодорожки 48 кГц,\n` +
  `// линейная шкала с единым хедрумом ${HEADROOM} (≈ +1.2 dBFS, inter-sample\n` +
  `// пики AAC), без per-track нормализации.\n` +
  `// Пересчёт: scripts/demo-peaks.mjs. Дорожки и комментарии демо-плеера\n` +
  `// синхронизированы с этими файлами.\n` +
  `export const DEMO_PEAKS: number[][] = [\n${arrays.join(",\n")},\n];\n`,
);
console.log("widgets/audio-review/demo-peaks.ts записан");
