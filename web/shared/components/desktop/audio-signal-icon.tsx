export function AudioSignalDesktop({ className }: { className?: string }) {
    return (
        <svg
            viewBox="0 0 310 132"
            fill="none"
            xmlns="http://w3.org"
            aria-hidden="true"
            className={className}
        >
            {/* Центральная горизонтальная ось */}
            <line
                x1="0"
                y1="66"
                x2="310"
                y2="66"
                className="stroke-decorative-muted"
                strokeWidth="1.5"
            />

            {/* 24 столбика с индивидуальной прозрачностью как на макете */}
            <g
                className="stroke-decorative"
                strokeWidth="3"
                strokeLinecap="round"
            >
                <line x1="6" y1="57" x2="6" y2="75" strokeOpacity="0.45" />
                <line x1="19" y1="52" x2="19" y2="80" strokeOpacity="0.55" />
                <line x1="32" y1="58" x2="32" y2="74" strokeOpacity="0.6" />
                <line x1="45" y1="43" x2="45" y2="89" strokeOpacity="0.75" />
                <line x1="58" y1="33" x2="58" y2="99" strokeOpacity="0.95" />
                <line x1="71" y1="48" x2="71" y2="84" strokeOpacity="0.85" />
                <line x1="84" y1="53" x2="84" y2="79" strokeOpacity="0.9" />
                <line x1="97" y1="27" x2="97" y2="105" strokeOpacity="0.45" />
                <line x1="110" y1="14" x2="110" y2="118" strokeOpacity="0.4" />
                <line x1="123" y1="34" x2="123" y2="98" strokeOpacity="0.35" />
                <line x1="136" y1="47" x2="136" y2="85" strokeOpacity="0.25" />
                <line x1="149" y1="37" x2="149" y2="95" strokeOpacity="0.35" />
                <line x1="162" y1="23" x2="162" y2="109" strokeOpacity="0.45" />
                <line x1="175" y1="4" x2="175" y2="128" strokeOpacity="0.5" />
                <line x1="188" y1="18" x2="188" y2="114" strokeOpacity="0.5" />
                <line x1="201" y1="33" x2="201" y2="99" strokeOpacity="0.5" />
                <line x1="214" y1="50" x2="214" y2="82" strokeOpacity="0.95" />
                <line x1="227" y1="24" x2="227" y2="108" strokeOpacity="0.8" />
                <line x1="240" y1="34" x2="240" y2="98" strokeOpacity="0.7" />
                <line x1="253" y1="47" x2="253" y2="85" strokeOpacity="0.55" />
                <line x1="266" y1="55" x2="266" y2="77" strokeOpacity="0.45" />
                <line x1="279" y1="47" x2="279" y2="85" strokeOpacity="0.5" />
                <line x1="292" y1="56" x2="292" y2="76" strokeOpacity="0.65" />
                <line x1="305" y1="60" x2="305" y2="72" strokeOpacity="0.85" />
            </g>
        </svg>
    );
}
