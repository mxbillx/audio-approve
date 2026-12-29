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
            className={`flex w-full flex-col items-start rounded-[12px] border p-3.5 text-left transition-colors active:scale-[0.99] disabled:opacity-50 ${active
                ? "border-ink bg-panel text-ink"
                : "border-line bg-panel/40 text-faint"
                }`}
        >
            <div className="flex w-full items-center justify-between text-[13px] font-semibold text-ink">
                <span>{title}</span>
                {active && (
                    <span className="flex size-5 items-center justify-center rounded-full bg-player text-accent">
                        <Check className="size-3" />
                    </span>
                )}
            </div>
            <span className="mt-1 text-[12px] leading-snug text-faint">{hint}</span>
        </button>
    );
}
