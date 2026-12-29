"use client";

import { Check } from "lucide-react";
import { THEMES_META } from "@/shared/config/themes";
import { AppTheme, useSettingsStore } from "@/features/settings/model/use-settings-store";

type Props = {
    id: AppTheme;
};

export function ThemeCard({ id }: Props) {
    const active = useSettingsStore((s) => s.theme === id);
    const setTheme = useSettingsStore((s) => s.setTheme);

    const { title, subtitle, icon: Icon, bg, accent } = THEMES_META[id];

    return (
        <button
            type="button"
            onClick={() => setTheme(id)}
            className={`flex flex-col items-start rounded-xl border p-3 text-left transition-all active:scale-[0.98] ${active ? "border-ink bg-panel" : "border-line bg-panel/50 text-faint"
                }`}
        >
            <div className="flex w-full items-center justify-between">
                <span className="flex size-7 items-center justify-center rounded-lg border border-line bg-bg/80 text-ink">
                    <Icon className="size-3.5" />
                </span>

                <div className="flex items-center gap-1.5">
                    <span className="flex items-center -space-x-1" aria-hidden="true">
                        <span
                            className="size-3 rounded-full border border-black/15"
                            style={{ backgroundColor: bg }}
                        />
                        <span
                            className="size-3 rounded-full border border-black/15"
                            style={{ backgroundColor: accent }}
                        />
                    </span>

                    {active && (
                        <span className="flex size-4 items-center justify-center rounded-full bg-accent text-accent-ink">
                            <Check className="size-2.5 stroke-[3]" />
                        </span>
                    )}
                </div>
            </div>

            <p className="mt-2.5 text-[13px] font-bold leading-tight text-ink">{title}</p>
            <p className="mt-0.5 line-clamp-1 text-[11px] leading-tight text-faint">
                {subtitle}
            </p>
        </button>
    );
}
