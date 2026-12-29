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
            className={`flex cursor-pointer items-center justify-between gap-2.5 rounded-xl border px-3 py-2.5 text-left transition-colors ${active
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

            <div className="flex shrink-0 items-center gap-2">
                <span className="flex items-center -space-x-1.5" aria-hidden="true">
                    <span
                        className="size-3.5 rounded-full border border-black/15"
                        style={{ backgroundColor: bg }}
                    />
                    <span
                        className="size-3.5 rounded-full border border-black/15"
                        style={{ backgroundColor: accent }}
                    />
                </span>

                {active && (
                    <span className="flex size-4 items-center justify-center rounded-full bg-accent text-accent-ink">
                        <Check className="size-2.5 stroke-[3]" />
                    </span>
                )}
            </div>
        </button>
    );
}
