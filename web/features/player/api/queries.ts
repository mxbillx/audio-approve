import { useQuery } from "@tanstack/react-query";
import { api } from "@/shared/api/client";
import { usePlayerStore } from "../model/player-store";
import { getVersionStream, getVersionWaveform } from "./requests";

export const playerKeys = {
    all: ["player"] as const,
    stream: (versionId: string, token?: string | null) =>
        [...playerKeys.all, "stream", versionId, token ?? "owner"] as const,
    waveform: (versionId: string, token?: string | null) =>
        [...playerKeys.all, "waveform", versionId, token ?? "owner"] as const,
};

export function useVersionStreamQuery(params: {
    versionId: string | null;
    durationMs?: number | null;
    bearerToken?: string | null;
    enabled?: boolean;
}) {
    const { versionId, durationMs, bearerToken, enabled = true } = params;

    return useQuery({
        queryKey: playerKeys.stream(versionId ?? "", bearerToken),
        queryFn: async () => {
            const res = await getVersionStream(versionId!, bearerToken);

            const streamUrl = res.url.startsWith("/api/")
                ? res.url
                : `/api${res.url.startsWith("/") ? "" : "/"}${res.url}`;

            usePlayerStore.getState().loadVersion({
                streamUrl,
                bearerToken: bearerToken ?? api.getAccessToken(),
                durationSec: (durationMs ?? 0) / 1000,
                preserveTime: true,
            });

            return res;
        },
        enabled: Boolean(versionId) && enabled,
        staleTime: 0,
        retry: false,
    });
}

export function useVersionWaveformQuery(
    versionId: string | null,
    bearerToken?: string | null,
    enabled = true
) {
    return useQuery({
        queryKey: playerKeys.waveform(versionId ?? "", bearerToken),
        queryFn: () => getVersionWaveform(versionId!, bearerToken),
        enabled: Boolean(versionId) && enabled,
        staleTime: Infinity, // wave.bin для готовой версии не меняется никогда
        gcTime: 1000 * 60 * 30,
        retry: false,
    });
}
