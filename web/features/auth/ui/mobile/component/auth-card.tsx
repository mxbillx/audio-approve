import type { ReactNode } from "react";
import { Wordmark } from "@/shared/components/mobile/wordmark";
import { appTextMobile } from "@/shared/styles/typography";

type AuthCardProps = {
    title: string;
    text: string;
    children: ReactNode;
    footer?: ReactNode;
};

export function AuthCard({ title, text, children, footer }: AuthCardProps) {
    return (
        <div className="flex min-h-dvh flex-col justify-between bg-bg px-5 pt-6 pb-8 text-ink">
            <div>
                <header className="flex h-10 items-center">
                    <Wordmark />
                </header>

                <div className="mt-8">
                    <p className={`${appTextMobile.eyebrow} mb-1.5`}>Аудиоревью</p>
                    <h1 className="font-sans text-[28px] font-bold leading-[1.15] tracking-tight text-ink">
                        {title}
                    </h1>
                    <p className="mt-2 text-[14px] leading-relaxed text-faint">{text}</p>

                    <div className="mt-7">{children}</div>
                </div>
            </div>

            {footer && (
                <div className="mt-8 text-center text-[11px] leading-relaxed text-faint/80">
                    {footer}
                </div>
            )}
        </div>
    );
}
