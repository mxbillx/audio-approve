export function AudioEmptyIconMobile({ className }: { className?: string }) {
    return (
        <svg
            viewBox="0 0 184 80"
            fill="none"
            xmlns="http://w3.org"
            aria-hidden="true"
            className={className}
        >
            {/* Пунктирная горизонтальная ось */}
            <line
                x1="0"
                y1="40"
                x2="184"
                y2="40"
                className="stroke-decorative-muted"
                strokeWidth="1.5"
                strokeDasharray="2.5 3.5"
            />

            {/* Левые столбики волны */}
            <g className="stroke-decorative" strokeWidth="2.25" strokeLinecap="round">
                <line x1="14" y1="34" x2="14" y2="46" strokeOpacity="0.65" />
                <line x1="22" y1="29" x2="22" y2="51" strokeOpacity="0.8" />
                <line x1="30" y1="22" x2="30" y2="58" strokeOpacity="0.95" />
                <line x1="38" y1="34" x2="38" y2="46" strokeOpacity="0.85" />
                <line x1="46" y1="27" x2="46" y2="53" strokeOpacity="0.9" />
            </g>

            {/* Правые столбики волны */}
            <g className="stroke-decorative" strokeWidth="2.25" strokeLinecap="round">
                <line x1="138" y1="27" x2="138" y2="53" strokeOpacity="0.9" />
                <line x1="146" y1="34" x2="146" y2="46" strokeOpacity="0.85" />
                <line x1="154" y1="22" x2="154" y2="58" strokeOpacity="0.95" />
                <line x1="162" y1="29" x2="162" y2="51" strokeOpacity="0.8" />
                <line x1="170" y1="34" x2="170" y2="46" strokeOpacity="0.65" />
            </g>

            {/* Центральный скруглённый квадрат */}
            <rect
                x="61"
                y="9"
                width="62"
                height="62"
                rx="16"
                className="fill-panel-active stroke-line"
                strokeWidth="1"
            />

            {/* Иконка документа с волной внутри */}
            <g
                className="stroke-decorative-accent"
                strokeWidth="2.25"
                strokeLinecap="round"
                strokeLinejoin="round"
            >
                <path d="M82 25H95L102 32V52C102 53.6569 100.657 55 99 55H82C80.3431 55 79 53.6569 79 52V28C79 26.3431 80.3431 25 82 25Z" />
                <path d="M94 25V32H102" />
                <line x1="86.5" y1="41" x2="86.5" y2="48" />
                <line x1="90.5" y1="38" x2="90.5" y2="51" />
                <line x1="94.5" y1="42" x2="94.5" y2="47" />
            </g>
        </svg>
    );
}
