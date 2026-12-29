import type { ReactNode } from "react";
import { Wordmark } from "@/shared/components/desktop/wordmark";
import { appTextDesktop } from "@/shared/styles/typography";

type AuthCardProps = {
    title: string;
    text: string;
    children: ReactNode;
    footer?: ReactNode;
};

export function AuthCard({ title, text, children, footer }: AuthCardProps) {
    return (
        <div className="relative flex min-h-dvh flex-col items-center justify-center bg-bg px-6 py-12 text-ink">
            {/* Мягкое тёплое свечение за карточкой */}
            <div
                aria-hidden
                className="pointer-events-none absolute inset-x-0 top-0 h-[480px] bg-[radial-gradient(ellipse_50%_50%_at_50%_0%,rgba(153,80,51,0.06),transparent)]"
            />

            <div className="relative w-full max-w-[400px]">
                <div className="mb-7 flex flex-col items-center gap-3 text-center">
                    <Wordmark />
                    <div>
                        <p className={`${appTextDesktop.eyebrow} mb-1 text-terracotta`}>
                            Аудиоревью
                        </p>
                        <h1 className="font-sans text-[30px] font-bold leading-tight tracking-tight text-ink">
                            {title}
                        </h1>
                        <p className="mt-2 text-[14px] leading-relaxed text-faint">{text}</p>
                    </div>
                </div>

                <div className="rounded-2xl border border-line bg-panel/75 p-7 shadow-xs">
                    {children}
                </div>

                {footer && (
                    <div className="mt-5 text-center text-[11px] leading-relaxed text-faint/80">
                        {footer}
                    </div>
                )}
            </div>
        </div>
    );
}
