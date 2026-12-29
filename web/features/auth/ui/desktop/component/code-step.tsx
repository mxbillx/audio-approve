"use client";

import { ArrowLeft } from "lucide-react";
import { Button } from "@/shared/components/desktop/button";
import { CodeInput } from "@/shared/components/desktop/code-input";
import { ErrorNote } from "@/shared/components/desktop/error-note";

type Props = {
    email: string;
    code: string;
    pending: boolean;
    error: string | null;
    resendIn: number;
    onCode: (code: string) => void;
    onResend: () => void;
    onBack: () => void;
};

function timer(seconds: number): string {
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

export function CodeStep({
    email,
    code,
    pending,
    error,
    resendIn,
    onCode,
    onResend,
    onBack,
}: Props) {
    const wrongCode = error !== null;

    return (
        <div className="flex flex-col gap-5">
            <CodeInput
                value={code}
                onChange={onCode}
                disabled={pending}
                invalid={wrongCode}
                autoFocus
            />

            {error && <ErrorNote text={error} />}

            <Button
                variant="ghost"
                size="sm"
                disabled={pending || resendIn > 0}
                onClick={onResend}
                className="w-full border border-line bg-bg/60 hover:bg-bg"
            >
                {resendIn > 0 ? (
                    <>
                        Отправить код повторно
                        <span className="font-mono text-faint tabular-nums">{timer(resendIn)}</span>
                    </>
                ) : (
                    "Отправить код повторно"
                )}
            </Button>

            <button
                type="button"
                onClick={onBack}
                disabled={pending}
                className="inline-flex items-center justify-center gap-1.5 text-[13px] font-medium text-reply transition-opacity hover:opacity-80 disabled:opacity-40"
            >
                <ArrowLeft className="size-3.5" />
                <span>Изменить почту</span>
                <span className="text-faint">({email})</span>
            </button>
        </div>
    );
}
