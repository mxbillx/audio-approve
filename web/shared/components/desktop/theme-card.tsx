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
            className={`flex cursor-pointer items-center justify-between gap-2.5 rounded-xl border px-3 py-2.5 text-left transition-colors disabled:opacity-50 ${active
                ? "border-ink bg-bg/95"
                : "border-line bg-bg/40 hover:border-faint/50"
                }`}
        >
            <div className="flex min-w-0 items-center gap-2.5">
                <span className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-line bg-panel text-ink">
                    <Icon className="size-3.5" />
                </span>
                <div className="min-w-0">
                    <p className="truncate text-[13px] font-bold leading-tight text-ink">
                        {title}
                    </p>
                    <p className="mt-0.5 truncate text-[11px] leading-tight text-faint">
                        {subtitle}
                    </p>
                </div>
            </div>

            <span
                aria-hidden="true"
                className="flex size-4 shrink-0 items-center justify-center rounded-full border border-black/15"
                style={{ backgroundColor: accent }}
            >
                {active && (
                    <Check className="size-2.5 stroke-[3] text-white drop-shadow-[0_1px_1px_rgba(0,0,0,0.45)]" />
                )}
            </span>
        </button>
    );
}
