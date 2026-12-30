// Контракты плеера и стриминга (VersionHandler: stream, wave.bin)

export type WaveformData = {
    peaks: Float32Array; // 2048 значений в диапазоне 0..1
    rms: Float32Array;   // 2048 значений в диапазоне 0..1
};

export type WaveformMarker = {
    id: string;
    timestampMs: number;
    count: number;
    active?: boolean;
};

// GET /versions/{version_id}/stream
export type VersionStreamResponse = {
    url: string;
};