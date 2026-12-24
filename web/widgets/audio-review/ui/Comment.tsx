import { Check } from "lucide-react";

interface CommentItemProps {
    author?: string;
    avatarText?: string;
    timeRange?: string;
    version?: string;
    text?: string;
    createdAt?: string;
    resolved?: boolean;
    onSeek?: () => void;
    onToggleResolve?: () => void;
}

export function CommentItem({
    author = "Артём",
    avatarText = "А",
    timeRange = "00:33 – 00:34",
    version = "v2",
    text = "Тут снейр чуть выстреливает по верхам, давай приберём на 2 дБ и хвост ревера покороче",
    createdAt = "5 мин назад",
    resolved = false,
    // onSeek,
    // onToggleResolve,
}: CommentItemProps) {
    return (
        <div
            className={`group flex items-start gap-3 rounded-xl px-2 py-1.5 transition-colors hover:bg-white/[0.03] ${resolved ? "opacity-50" : ""}`}

        >
            {/* Компактный аватар */}
            <div className="mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-amber-500/15 text-xs font-medium text-amber-200 ring-1 ring-amber-400/20">
                {avatarText}
            </div>

            {/* Основной контент */}
            <div className="min-w-0 flex-1">
                {/* Верхняя строчка: имя + бейдж тайминга + версия + время */}
                <div className="flex flex-wrap items-center gap-1.5">
                    <span className="text-[13px] font-medium text-zinc-200">
                        {author}
                    </span>

                    {/* Кликабельный таймкод в цвет волны */}
                    <button
                        type="button"
                        // onClick={onSeek}
                        className="inline-flex items-center rounded-md bg-amber-400/15 px-1.5 py-0.5 font-mono text-[11px] font-medium text-amber-200 transition-colors hover:bg-amber-400/25"
                    >
                        {timeRange}
                    </button>

                    {/* Бейдж версии */}
                    <span className="rounded-md bg-white/[0.06] px-1.5 py-0.5 font-mono text-[10px] text-zinc-400">
                        {version}
                    </span>

                    <span className="ml-auto text-[11px] text-zinc-500">{createdAt}</span>
                </div>

                {/* Текст правки — максимально читаемый */}
                <p
                    className={`mt-1 text-[13.5px] leading-snug text-zinc-100/90 ${resolved ? "line-through text-zinc-400" : ""
                        }`}
                >
                    {text}
                </p>
            </div>

            {/* Чекбокс «готово» (виден при наведении или если уже выполнено) */}
            <button
                type="button"
                // onClick={onToggleResolve}
                title={resolved ? "Вернуть в работу" : "Отметить выполненным"}
                className={`mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-lg border transition-all ${resolved
                    ? "border-amber-400/40 bg-amber-400/20 text-amber-200"
                    : "border-white/[0.08] bg-transparent text-transparent hover:border-white/20 hover:text-zinc-400 group-hover:border-white/15 group-hover:text-zinc-500"
                    }`}
            >
                <Check className="h-3.5 w-3.5" />
            </button>
        </div>
    );
}