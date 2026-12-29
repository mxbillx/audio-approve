export function Wordmark() {
    return (
        <div className="inline-flex items-center gap-2.5 select-none">
            {/* Иконка волны в тёмном студийном квадрате с тёплой персиковой волной */}
            <span className="flex size-8 items-center justify-center rounded-[10px] bg-player text-decorative shadow-xs">
                <svg
                    width="18"
                    height="18"
                    viewBox="0 0 18 18"
                    fill="none"
                    aria-hidden="true"
                >
                    <rect x="2" y="7" width="2" height="4" rx="1" fill="currentColor" />
                    <rect x="5.5" y="4" width="2" height="10" rx="1" fill="currentColor" />
                    <rect x="9" y="2" width="2" height="14" rx="1" fill="currentColor" />
                    <rect x="12.5" y="5.5" width="2" height="7" rx="1" fill="currentColor" />
                    <rect x="16" y="7.5" width="2" height="3" rx="1" fill="currentColor" />
                </svg>
            </span>

            {/* Текстовый логотип */}
            <span className="font-display text-[17px] font-bold tracking-tight text-ink">
                Audio<span className="text-decorative-accent">Approve</span>
            </span>
        </div>
    );
}
