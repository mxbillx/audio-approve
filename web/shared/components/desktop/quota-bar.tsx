type Props = {
    label: string;
    value: string;
    percent: number;
};

export function QuotaBar({ label, value, percent }: Props) {
    return (
        <div className="flex flex-col gap-2 rounded-2xl border border-line bg-bg/60 p-4">
            <div className="flex items-center justify-between text-[13px]">
                <span className="font-medium text-faint">{label}</span>
                <span className="font-mono font-semibold tabular-nums text-ink">{value}</span>
            </div>
            <div className="h-2 w-full overflow-hidden rounded-full bg-panel">
                <div
                    className="h-full rounded-full bg-accent transition-all"
                    style={{ width: `${percent}%` }}
                />
            </div>
        </div>
    );
}
