import type { AccessMode, ProcessingStatus } from "../api/contracts";

export function formatDuration(ms: number | null): string {
    if (!ms || ms <= 0) return "—:—";
    const totalSec = Math.floor(ms / 1000);
    const min = Math.floor(totalSec / 60);
    const sec = totalSec % 60;
    return `${String(min).padStart(2, "0")}:${String(sec).padStart(2, "0")}`;
}

export function formatTimeSec(sec: number): string {
    if (!Number.isFinite(sec) || sec <= 0) return "00:00";
    const total = Math.floor(sec);
    const m = Math.floor(total / 60);
    const s = total % 60;
    return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}


export function formatFileSize(bytes: number): string {
    if (bytes <= 0) return "0 Б";
    const mb = bytes / (1024 * 1024);
    if (mb >= 1) return `${mb.toFixed(1)} МБ`;
    const kb = bytes / 1024;
    return `${Math.round(kb)} КБ`;
}

export const PROCESSING_META: Record<
    ProcessingStatus,
    { label: string; badgeClass: string }
> = {
    pending: {
        label: "В очереди",
        badgeClass: "bg-panel text-faint",
    },
    processing: {
        label: "Обработка...",
        badgeClass: "bg-status-progress-bg text-status-progress-ink",
    },
    ready: {
        label: "Готово",
        badgeClass: "bg-status-resolved-bg text-status-resolved-ink",
    },
    failed: {
        label: "Ошибка",
        badgeClass: "bg-status-rejected-bg text-status-rejected-ink",
    },
};

export const ROOM_ACCESS_LABELS: Record<AccessMode, string> = {
    public: "Публичная",
    password: "По паролю",
    private: "Приватная",
};
