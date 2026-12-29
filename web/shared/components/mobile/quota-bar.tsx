type Props = {
    label: string;
    value: string;
    percent: number;
};

export function QuotaBar({ label, value, percent }: Props) {
    return (
        <div className="flex flex-col gap-1.5">
            <div className="flex items-center justify-between text-[12px]">
                <span className="font-medium text-faint">{label}</span>
                <span className="font-mono font-semibold tabular-nums text-ink">{value}</span>
            </div>
            <div className="h-1.5 w-full overflow-hidden rounded-full bg-bg/90">
                <div
                    className="h-full rounded-full bg-accent transition-all"
                    style={{ width: `${percent}%` }}
                />
            </div>
        </div>
    );
}