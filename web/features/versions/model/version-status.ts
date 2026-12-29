import type { ProcessingStatus } from "../api/contracts";

export const VERSION_STATUS_CONFIG: Record<
    ProcessingStatus,
    { label: string; badgeClass: string }
> = {
    pending: {
        label: "В очереди",
        badgeClass: "bg-status-open-bg text-status-open-ink",
    },
    processing: {
        label: "Обработка",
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
