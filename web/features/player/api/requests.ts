import { api } from "@/shared/api/client";
import type { VersionStreamResponse, WaveformData } from "./contracts";

export function parseWaveBin(buffer: ArrayBuffer): WaveformData {
    const bytes = new Uint8Array(buffer);
    const pairCount = Math.floor(bytes.length / 2);
    const peaks = new Float32Array(pairCount);
    const rms = new Float32Array(pairCount);

    for (let i = 0; i < pairCount; i++) {
        peaks[i] = bytes[i * 2] / 255;
        rms[i] = bytes[i * 2 + 1] / 255;
    }

    return { peaks, rms };
}

function buildAuthOptions(bearerToken?: string | null) {
    if (!bearerToken) return undefined;
    return {
        auth: false,
        skipAuthRefresh: true,
        headers: {
            Authorization: `Bearer ${bearerToken}`,
        },
    };
}

export function getVersionStream(versionId: string, bearerToken?: string | null) {
    return api.get<VersionStreamResponse>(
        `/versions/${encodeURIComponent(versionId)}/stream`,
        buildAuthOptions(bearerToken)
    );
}

export async function getVersionWaveform(
    versionId: string,
    bearerToken?: string | null
): Promise<WaveformData> {
    const buffer = await api.getArrayBuffer(
        `/versions/${encodeURIComponent(versionId)}/stream/wave.bin`,
        buildAuthOptions(bearerToken)
    );
    return parseWaveBin(buffer);
}
