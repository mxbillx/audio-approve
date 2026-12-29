import { Check } from "lucide-react";

type Props = {
    title: string;
    hint: string;
    active: boolean;
    disabled?: boolean;
    onClick: () => void;
};

export function OptionCard({ title, hint, active, disabled, onClick }: Props) {
    return (
        <button
            type="button"
            disabled={disabled}
            onClick={onClick}
            className={`flex cursor-pointer flex-col items-start rounded-[10px] border p-3 text-left transition-colors hover:border-faint/50 disabled:pointer-events-none disabled:opacity-50 ${active
                ? "border-ink bg-panel text-ink"
                : "border-line bg-bg text-faint"
                }`}
        >
            <div className="flex w-full items-center justify-between text-[13px] font-semibold text-ink">
                <span>{title}</span>
                {active && (
                    <span className="flex size-4 items-center justify-center rounded-full bg-player text-accent">
                        <Check className="size-2.5" />
                    </span>
                )}
            </div>
            <span className="mt-1 text-[11px] leading-snug text-faint">{hint}</span>
        </button>
    );
}
