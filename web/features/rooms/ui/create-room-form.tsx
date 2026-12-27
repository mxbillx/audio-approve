import { useState, type FormEvent } from "react";
import { ArrowLeft, Check } from "lucide-react";
import { Button } from "@/shared/components/button";
import type { AccessMode, CreateRoomRequest } from "../api/contracts";

type Props = {
    isSubmitting: boolean;
    onBack: () => void;
    onSubmit: (payload: CreateRoomRequest) => Promise<void>;
};

const ACCESS_OPTIONS: Array<{ value: AccessMode; title: string; hint: string }> = [
    { value: "public", title: "Публичная", hint: "Доступна всем по прямой ссылке" },
    { value: "password", title: "По паролю", hint: "Гости вводят пароль перед прослушиванием" },
    { value: "private", title: "Приватная", hint: "Видна только вам" },
];

export function CreateRoomForm({ isSubmitting, onBack, onSubmit }: Props) {
    const [title, setTitle] = useState("");
    const [accessMode, setAccessMode] = useState<AccessMode>("public");
    const [password, setPassword] = useState("");
    const [localError, setLocalError] = useState<string | null>(null);

    const handleSubmit = async (e: FormEvent) => {
        e.preventDefault();
        setLocalError(null);

        const trimmedTitle = title.trim();
        if (!trimmedTitle) {
            setLocalError("Укажите название комнаты");
            return;
        }

        if (accessMode === "password" && !password.trim()) {
            setLocalError("Введите пароль для комнаты");
            return;
        }

        // Не отправляем лишнее поле password, если режим != password (DisallowUnknownFields / чистый контракт)
        const payload: CreateRoomRequest = {
            title: trimmedTitle,
            access_mode: accessMode,
            ...(accessMode === "password" ? { password } : {}),
        };

        await onSubmit(payload);
    };

    return (
        <form onSubmit={handleSubmit} className="flex flex-col gap-5">
            <div className="flex items-center gap-3">
                <button
                    type="button"
                    onClick={onBack}
                    disabled={isSubmitting}
                    className="inline-flex size-8 items-center justify-center rounded-lg border border-white/10 text-faint transition-colors hover:border-white/25 hover:text-ink disabled:opacity-50"
                    aria-label="Назад к списку"
                >
                    <ArrowLeft className="size-4" />
                </button>
                <div>
                    <h1 className="text-lg font-medium text-ink">Новая комната</h1>
                    <p className="text-xs text-faint">Настройте название и уровень доступа</p>
                </div>
            </div>

            <div className="flex flex-col gap-1.5">
                <label htmlFor="room-title" className="text-xs font-medium text-faint">
                    Название
                </label>
                <input
                    id="room-title"
                    type="text"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder="Например: Ночной синт — мастер v3"
                    autoFocus
                    disabled={isSubmitting}
                    className="h-10 rounded-[10px] border border-white/10 bg-bg px-3 text-sm text-ink placeholder:text-faint/60 focus:border-white/30 focus:outline-none"
                />
            </div>

            <div className="flex flex-col gap-2">
                <span className="text-xs font-medium text-faint">Доступ</span>
                <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
                    {ACCESS_OPTIONS.map((opt) => {
                        const active = accessMode === opt.value;
                        return (
                            <button
                                key={opt.value}
                                type="button"
                                disabled={isSubmitting}
                                onClick={() => setAccessMode(opt.value)}
                                className={`flex flex-col items-start rounded-[10px] border p-3 text-left transition-colors ${active
                                    ? "border-white/40 bg-white/5 text-ink"
                                    : "border-white/10 bg-bg text-faint hover:border-white/20"
                                    }`}
                            >
                                <div className="flex w-full items-center justify-between text-xs font-medium text-ink">
                                    <span>{opt.title}</span>
                                    {active && <Check className="size-3.5" />}
                                </div>
                                <span className="mt-1 text-[11px] leading-snug text-faint">{opt.hint}</span>
                            </button>
                        );
                    })}
                </div>
            </div>

            {accessMode === "password" && (
                <div className="flex flex-col gap-1.5">
                    <label htmlFor="room-password" className="text-xs font-medium text-faint">
                        Пароль для входа в комнату
                    </label>
                    <input
                        id="room-password"
                        type="password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        placeholder="Минимум 4 символа"
                        disabled={isSubmitting}
                        className="h-10 rounded-[10px] border border-white/10 bg-bg px-3 text-sm text-ink placeholder:text-faint/60 focus:border-white/30 focus:outline-none"
                    />
                </div>
            )}

            {localError && <p className="text-xs text-red-400">{localError}</p>}

            <div className="flex items-center justify-end gap-2 pt-1">
                <Button type="button" variant="ghost" onClick={onBack} disabled={isSubmitting}>
                    Отмена
                </Button>
                <Button type="submit" disabled={isSubmitting}>
                    {isSubmitting ? "Создаём..." : "Создать"}
                </Button>
            </div>
        </form>
    );
}
