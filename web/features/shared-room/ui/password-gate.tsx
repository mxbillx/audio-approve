import { useState, type FormEvent } from "react";
import { Lock } from "lucide-react";
import { Button } from "@/shared/components/button";

type Props = {
    isSubmitting: boolean;
    error?: string;
    onSubmit: (password: string) => Promise<void>;
};

export function PasswordGate({ isSubmitting, error, onSubmit }: Props) {
    const [password, setPassword] = useState("");

    const handleSubmit = async (e: FormEvent) => {
        e.preventDefault();
        if (!password.trim()) return;
        await onSubmit(password);
    };

    return (
        <div className="mx-auto flex min-h-[70vh] w-full max-w-sm flex-col justify-center px-4">
            <form
                onSubmit={handleSubmit}
                className="flex flex-col gap-4 rounded-2xl border border-line bg-panel p-6 shadow-xs"
            >
                <div className="flex size-10 items-center justify-center rounded-xl bg-panel-2 text-ink">
                    <Lock className="size-4" />
                </div>

                <div>
                    <h1 className="text-base font-medium text-ink">Комната защищена паролем</h1>
                    <p className="mt-1 text-xs leading-relaxed text-faint">
                        Введите пароль, который передал автор трека, чтобы открыть прослушивание.
                    </p>
                </div>

                <input
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    placeholder="Пароль комнаты"
                    autoFocus
                    disabled={isSubmitting}
                    className="h-10 rounded-[10px] border border-line bg-bg px-3 text-sm text-ink placeholder:text-faint/60 focus:border-ink focus:outline-none"
                />

                {error && <p className="text-xs text-red-600">{error}</p>}

                <Button type="submit" disabled={isSubmitting || !password.trim()} className="w-full">
                    {isUnlockingLabel(isSubmitting)}
                </Button>
            </form>
        </div>
    );
}

function isUnlockingLabel(loading: boolean) {
    return loading ? "Проверяем..." : "Войти в комнату";
}
