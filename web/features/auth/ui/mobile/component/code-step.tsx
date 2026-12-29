"use client";

import { ArrowLeft } from "lucide-react";
import { Button } from "@/shared/components/mobile/button";
import { CodeInput } from "@/shared/components/mobile/code-input";
import { ErrorNote } from "@/shared/components/mobile/error-note";

type Props = {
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
        <div className="flex flex-col gap-4">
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
                size="md"
                disabled={pending || resendIn > 0}
                onClick={onResend}
                className="mt-1 h-12 w-full bg-panel/80 text-[13px]"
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
                className="inline-flex h-11 w-full items-center justify-center gap-1.5 rounded-[10px] text-[13px] font-semibold text-reply transition-colors active:bg-panel/60 disabled:opacity-40"
            >
                <ArrowLeft className="size-4" />
                <span>Изменить почту</span>
            </button>
        </div>
    );
}
