export function formatStorage(bytes: number): string {
    if (bytes <= 0) return "0 МБ";
    const gb = bytes / (1024 * 1024 * 1024);
    if (gb >= 1) {
        return `${Number.isInteger(gb) ? gb : gb.toFixed(1)} ГБ`;
    }
    const mb = bytes / (1024 * 1024);
    return `${mb >= 10 ? Math.round(mb) : mb.toFixed(1)} МБ`;
}

export function formatMaxDuration(ms: number): string {
    const totalMinutes = Math.round(ms / 60_000);
    if (totalMinutes < 60) return `${totalMinutes} мин`;
    const hours = Math.floor(totalMinutes / 60);
    const mins = totalMinutes % 60;
    return mins > 0 ? `${hours} ч ${mins} мин` : `${hours} ч`;
}

export function calcUsagePercent(used: number, max: number): number {
    if (max <= 0) return 0;
    return Math.min(100, Math.max(0, Math.round((used / max) * 100)));
}
