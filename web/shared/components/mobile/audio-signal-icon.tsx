export function AudioSignalMobile({ className }: { className?: string }) {
    return (
        <svg
            viewBox="0 0 160 68"
            fill="none"
            xmlns="http://w3.org"
            aria-hidden="true"
            className={className}
        >
            {/* Центральная горизонтальная ось */}
            <line
                x1="0"
                y1="34"
                x2="160"
                y2="34"
                className="stroke-decorative-muted"
                strokeWidth="1.5"
            />

            {/* 24 столбика, адаптированные под компактный размер */}
            <g
                className="stroke-decorative"
                strokeWidth="2.5"
                strokeLinecap="round"
            >
                <line x1="3.5" y1="29" x2="3.5" y2="39" strokeOpacity="0.45" />
                <line x1="10" y1="27" x2="10" y2="41" strokeOpacity="0.55" />
                <line x1="16.5" y1="30" x2="16.5" y2="38" strokeOpacity="0.6" />
                <line x1="23" y1="22" x2="23" y2="46" strokeOpacity="0.75" />
                <line x1="29.5" y1="17" x2="29.5" y2="51" strokeOpacity="0.95" />
                <line x1="36" y1="25" x2="36" y2="43" strokeOpacity="0.85" />
                <line x1="42.5" y1="27" x2="42.5" y2="41" strokeOpacity="0.9" />
                <line x1="49" y1="14" x2="49" y2="54" strokeOpacity="0.45" />
                <line x1="55.5" y1="7" x2="55.5" y2="61" strokeOpacity="0.4" />
                <line x1="62" y1="18" x2="62" y2="50" strokeOpacity="0.35" />
                <line x1="68.5" y1="24" x2="68.5" y2="44" strokeOpacity="0.25" />
                <line x1="75" y1="19" x2="75" y2="49" strokeOpacity="0.35" />
                <line x1="81.5" y1="12" x2="81.5" y2="56" strokeOpacity="0.45" />
                <line x1="88" y1="2" x2="88" y2="66" strokeOpacity="0.5" />
                <line x1="94.5" y1="9" x2="94.5" y2="59" strokeOpacity="0.5" />
                <line x1="101" y1="17" x2="101" y2="51" strokeOpacity="0.5" />
                <line x1="107.5" y1="26" x2="107.5" y2="42" strokeOpacity="0.95" />
                <line x1="114" y1="12" x2="114" y2="56" strokeOpacity="0.8" />
                <line x1="120.5" y1="18" x2="120.5" y2="50" strokeOpacity="0.7" />
                <line x1="127" y1="24" x2="127" y2="44" strokeOpacity="0.55" />
                <line x1="133.5" y1="28" x2="133.5" y2="40" strokeOpacity="0.45" />
                <line x1="140" y1="24" x2="140" y2="44" strokeOpacity="0.5" />
                <line x1="146.5" y1="29" x2="146.5" y2="39" strokeOpacity="0.65" />
                <line x1="153" y1="31" x2="153" y2="37" strokeOpacity="0.85" />
            </g>
        </svg>
    );
}
