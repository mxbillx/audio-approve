import type { Comment } from "@/features/shared-room/api/contracts";
import type { WaveformMarker } from "../api/contracts";


export function buildWaveformMarkers(
    comments: Comment[],
    durationSec: number,
    activeCommentId?: string | null
): WaveformMarker[] {
    // Берём только корневые комментарии (ответы parent_id не плодят лишние точки на волне)
    const roots = comments
        .filter((c) => c.parent_id === null)
        .sort((a, b) => a.timestamp_ms - b.timestamp_ms);

    if (roots.length === 0 || durationSec <= 0) return [];

    // Порог склейки: 2.5% от общей длительности трека
    const thresholdMs = durationSec * 1000 * 0.025;
    const clusters: WaveformMarker[] = [];

    for (const c of roots) {
        const last = clusters[clusters.length - 1];
        const isActive = c.id === activeCommentId;

        if (last && c.timestamp_ms - last.timestampMs <= thresholdMs) {
            last.count += 1;
            if (isActive) {
                last.active = true;
                last.id = c.id;
            }
        } else {
            clusters.push({
                id: c.id,
                timestampMs: c.timestamp_ms,
                count: 1,
                active: isActive,
            });
        }
    }

    return clusters;
}
