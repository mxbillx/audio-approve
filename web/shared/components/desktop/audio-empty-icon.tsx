export function AudioEmptyIconDesktop({ className }: { className?: string }) {
    return (
        <svg
            viewBox="0 0 240 100"
            fill="none"
            xmlns="http://w3.org"
            aria-hidden="true"
            className={className}
        >
            {/* Пунктирная горизонтальная ось */}
            <line
                x1="0"
                y1="50"
                x2="240"
                y2="50"
                className="stroke-decorative-muted"
                strokeWidth="1.5"
                strokeDasharray="3 4"
            />

            {/* Левые столбики волны (5 шт.) */}
            <g className="stroke-decorative" strokeWidth="2.5" strokeLinecap="round">
                <line x1="20" y1="43" x2="20" y2="57" strokeOpacity="0.65" />
                <line x1="31" y1="36" x2="31" y2="64" strokeOpacity="0.8" />
                <line x1="42" y1="27" x2="42" y2="73" strokeOpacity="0.95" />
                <line x1="53" y1="42" x2="53" y2="58" strokeOpacity="0.85" />
                <line x1="64" y1="34" x2="64" y2="66" strokeOpacity="0.9" />
            </g>

            {/* Правые столбики волны (5 шт.) */}
            <g className="stroke-decorative" strokeWidth="2.5" strokeLinecap="round">
                <line x1="176" y1="34" x2="176" y2="66" strokeOpacity="0.9" />
                <line x1="187" y1="42" x2="187" y2="58" strokeOpacity="0.85" />
                <line x1="198" y1="27" x2="198" y2="73" strokeOpacity="0.95" />
                <line x1="209" y1="36" x2="209" y2="64" strokeOpacity="0.8" />
                <line x1="220" y1="43" x2="220" y2="57" strokeOpacity="0.65" />
            </g>

            {/* Центральный скруглённый квадрат (сквиркл) */}
            <rect
                x="82"
                y="12"
                width="76"
                height="76"
                rx="20"
                className="fill-panel-active stroke-line"
                strokeWidth="1"
            />

            {/* Иконка документа с загнутым уголком и волной внутри */}
            <g
                className="stroke-decorative-accent"
                strokeWidth="2.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            >
                <path d="M108 32H123L132 41V64C132 66.2091 130.209 68 128 68H108C105.791 68 104 66.2091 104 64V36C104 33.7909 105.791 32 108 32Z" />
                <path d="M122 32V41H132" />
                {/* Три столбика аудио внутри документа */}
                <line x1="113" y1="51" x2="113" y2="59" />
                <line x1="118" y1="47" x2="118" y2="63" />
                <line x1="123" y1="52" x2="123" y2="58" />
            </g>
        </svg>
    );
}
