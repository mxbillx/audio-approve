"use client";

import { useState, type SubmitEvent } from "react";
import { Lock } from "lucide-react";
import { ApiError } from "@/shared/api/api-error";
import { Button } from "@/shared/components/mobile/button";
import { ErrorNote } from "@/shared/components/mobile/error-note";
import { PasswordInput } from "@/shared/components/mobile/password-input";
import { useUnlockSharedRoomMutation } from "../api/queries";
import { mapUnlockError } from "../model/errors";
import { useSharedRoomStore } from "../model/use-shared-room-store";

type Props = {
    slug: string;
};

export function PasswordGate({ slug }: Props) {
    const [password, setPassword] = useState("");

    const unlockError = useSharedRoomStore((s) => s.unlockErrorBySlug[slug]);
    const setGuestToken = useSharedRoomStore((s) => s.setGuestToken);
    const clearGuestToken = useSharedRoomStore((s) => s.clearGuestToken);
    const setUnlockError = useSharedRoomStore((s) => s.setUnlockError);

    const unlockMutation = useUnlockSharedRoomMutation(slug);

    const handleSubmit = async (e: SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        if (!password.trim()) return;

        setUnlockError(slug, undefined);
        try {
            const res = await unlockMutation.mutateAsync({ password });
            setGuestToken(slug, res.guest_token, res.expires_in);
        } catch (err) {
            if (err instanceof ApiError && err.code === "password_not_required") {
                clearGuestToken(slug);
                return;
            }
            setUnlockError(slug, mapUnlockError(err));
        }
    };

    return (
        <div className="flex min-h-dvh flex-col justify-center bg-bg px-5 py-8 text-ink">
            <form
                onSubmit={handleSubmit}
                className="mx-auto flex w-full max-w-sm flex-col gap-4 rounded-2xl border border-line bg-panel/75 p-6"
            >
                <div className="flex size-10 items-center justify-center rounded-xl bg-player text-accent">
                    <Lock className="size-4" />
                </div>

                <div>
                    <h1 className="font-sans text-[20px] font-bold tracking-tight text-ink">
                        Комната защищена паролем
                    </h1>
                    <p className="mt-1 text-[13px] leading-relaxed text-faint">
                        Введите пароль, который передал автор трека, чтобы открыть прослушивание.
                    </p>
                </div>

                <PasswordInput
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    placeholder="Пароль комнаты"
                    autoFocus
                    disabled={unlockMutation.isPending}
                />

                {unlockError && <ErrorNote text={unlockError} />}

                <Button
                    type="submit"
                    size="md"
                    disabled={unlockMutation.isPending || !password.trim()}
                    className="mt-1 w-full"
                >
                    {unlockMutation.isPending ? "Проверяем..." : "Войти в комнату"}
                </Button>
            </form>
        </div>
    );
}
