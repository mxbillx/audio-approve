import Link from "next/link";
import { ArrowLeft, VolumeX } from "lucide-react";
import { Wordmark } from "@/shared/components/desktop/wordmark";
import { routes } from "@/shared/config/routes";

export default function NotFoundPage() {
    return (
        <div className="flex min-h-dvh flex-col justify-between bg-bg px-5 py-6 text-ink">
            <header className="mx-auto flex w-full max-w-4xl items-center">
                <Link href={routes.home()} aria-label="На главную">
                    <Wordmark />
                </Link>
            </header>

            <main className="mx-auto flex w-full max-w-md flex-col items-center text-center">
                <div className="flex size-12 items-center justify-center rounded-2xl bg-player text-accent shadow-xs">
                    <VolumeX className="size-6" />
                </div>

                <p className="mt-5 font-sans text-[11px] font-bold uppercase tracking-wider text-terracotta">
                    Ошибка 404
                </p>

                <h1 className="mt-1.5 font-sans text-[28px] font-bold leading-tight tracking-tight text-ink sm:text-[32px]">
                    Страница не найдена
                </h1>

                <p className="mt-2.5 max-w-xs text-[13px] leading-relaxed text-faint sm:text-[14px]">
                    Возможно, ссылка устарела, проект был удалён владельцем или в адресе закралась опечатка.
                </p>

                <div className="mt-7">
                    <Link
                        href={routes.rooms()}
                        className="inline-flex h-11 items-center justify-center gap-2 rounded-[11px] bg-player px-5 font-sans text-[13px] font-semibold text-player-text shadow-xs transition-colors hover:bg-player-input"
                    >
                        <ArrowLeft className="size-4" />
                        <span>Перейти к проектам</span>
                    </Link>
                </div>
            </main>

            <footer className="text-center text-[11px] text-faint/70">
                AudioApprove — согласование треков по одной ссылке
            </footer>
        </div>
    );
}
