"use client";

import { Check } from "lucide-react";
import { THEMES_META } from "@/shared/config/themes";
import {
    AppTheme,
    useSettingsStore,
} from "@/features/settings/model/use-settings-store";

type Props = {
    id: AppTheme;
    selected?: boolean;
    disabled?: boolean;
    onSelect?: (id: AppTheme) => void;
};

export function ThemeCard({ id, selected, disabled = false, onSelect }: Props) {
    const storeActive = useSettingsStore((s) => s.theme === id);
    const storeSetTheme = useSettingsStore((s) => s.setTheme);

    const active = selected !== undefined ? selected : storeActive;
    const handleClick = () => {
        if (onSelect) {
            onSelect(id);
        } else {
            storeSetTheme(id);
        }
    };

    const { title, subtitle, icon: Icon, accent } = THEMES_META[id];

    return (
        <button
            type="button"
            disabled={disabled}
            onClick={handleClick}
            className={`flex flex-col items-start rounded-xl border p-3 text-left transition-all active:scale-[0.98] disabled:opacity-50 ${active ? "border-ink bg-panel" : "border-line bg-panel/50 text-faint"
                }`}
        >
            <div className="flex w-full items-center justify-between">
                <span className="flex size-7 items-center justify-center rounded-lg border border-line bg-bg/80 text-ink">
                    <Icon className="size-3.5" />
                </span>

                <span
                    aria-hidden="true"
                    className="flex size-4 items-center justify-center rounded-full border border-black/15"
                    style={{ backgroundColor: accent }}
                >
                    {active && (
                        <Check className="size-2.5 stroke-[3] text-white drop-shadow-[0_1px_1px_rgba(0,0,0,0.45)]" />
                    )}
                </span>
            </div>

            <p className="mt-2.5 text-[13px] font-bold leading-tight text-ink">{title}</p>
            <p className="mt-0.5 line-clamp-1 text-[11px] leading-tight text-faint">
                {subtitle}
            </p>
        </button>
    );
}

