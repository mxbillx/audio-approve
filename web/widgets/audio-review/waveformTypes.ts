export interface WaveformLevel {
    /** Сырой 5-байтовый буфер: [peak, rms, r, g, b, ...] */
    data: Uint8Array;
    /** Точек в секунду: 2 (Level 0), 10 (Level 1) или 100 (Level 2) */
    pps: number;
}

export interface WaveformLevelsMap {
    level0?: WaveformLevel;
    level1?: WaveformLevel;
    level2?: WaveformLevel;
}

export interface WaveformUrls {
    level0?: string;
    level1?: string;
    level2?: string;
}

export const WAVEFORM_LEGEND = [
    { id: 'low', label: 'Low', range: '20–250 Гц', color: '#FF9614' },
    { id: 'mid', label: 'Mid', range: '250–1600 Гц', color: '#8264FF' },
    { id: 'high', label: 'High', range: '1.6–4 кГц', color: '#00E6FF' },
] as const;
