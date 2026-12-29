"use client";

import Link from "next/link";
import { Disc3, Snowflake } from "lucide-react";
import { routes } from "@/shared/config/routes";
import { Button } from "@/shared/components/button";
import { useSharedRoomQuery } from "../api/queries";
import {
    readGuestToken,
    resolveSharedRoomState,
    useSharedRoomStore,
} from "../model/use-shared-room-store";
import { PasswordGate } from "./password-gate";

type Props = {
    slug: string;
};

export function SharedRoomScreen({ slug }: Props) {
    const tokenInStore = useSharedRoomStore((s) => s.tokensBySlug[slug]);
    const guestToken = tokenInStore !== undefined ? tokenInStore : readGuestToken(slug);

    const roomQuery = useSharedRoomQuery(slug, guestToken);

    const state = resolveSharedRoomState({
        data: roomQuery.data,
        error: roomQuery.error,
        isLoading: roomQuery.isLoading,
    });

    if (state.status === "loading") {
        return (
            <div className="mx-auto flex min-h-[70vh] w-full max-w-2xl items-center justify-center px-4 text-sm text-faint">
                Загружаем комнату...
            </div>
        );
    }

    if (state.status === "password_required") {
        return <PasswordGate slug={slug} />;
    }

    if (state.status === "frozen") {
        return (
            <div className="mx-auto flex min-h-[70vh] w-full max-w-sm flex-col items-center justify-center gap-3 px-4 text-center">
                <div className="flex size-10 items-center justify-center rounded-xl bg-panel-2 text-faint">
                    <Snowflake className="size-4" />
                </div>
                <h1 className="text-base font-medium text-ink">Комната заморожена</h1>
                <p className="text-xs leading-relaxed text-faint">
                    Доступ к прослушиванию приостановлен владельцем или по условиям тарифа.
                </p>
                <Link href={routes.home()} className="mt-2">
                    <Button variant="ghost">На главную</Button>
                </Link>
            </div>
        );
    }

    if (state.status === "not_found") {
        return (
            <div className="mx-auto flex min-h-[70vh] w-full max-w-sm flex-col items-center justify-center gap-3 px-4 text-center">
                <h1 className="text-base font-medium text-ink">Комната недоступна</h1>
                <p className="text-xs leading-relaxed text-faint">
                    Ссылка недействительна, комната приватная или была удалена владельцем.
                </p>
                <Link href={routes.home()} className="mt-2">
                    <Button variant="ghost">На главную</Button>
                </Link>
            </div>
        );
    }

    if (state.status === "error") {
        return (
            <div className="mx-auto flex min-h-[70vh] w-full max-w-sm flex-col items-center justify-center gap-3 px-4 text-center">
                <p className="text-sm text-ink">{state.message}</p>
                <Button variant="ghost" onClick={() => void roomQuery.refetch()}>
                    Повторить
                </Button>
            </div>
        );
    }

    const { room } = state;

    return (
        <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-4 py-8">
            <header className="flex items-start justify-between gap-3 border-b border-line pb-4">
                <div>
                    <h1 className="text-lg font-medium text-ink">{room.title}</h1>
                    <p className="mt-0.5 font-mono text-xs text-faint">/{room.share_slug}</p>
                </div>

                <Link
                    href={routes.home()}
                    className="text-xs text-faint transition-colors hover:text-ink"
                >
                    Создать свою
                </Link>
            </header>

            {room.versions.length === 0 ? (
                <div className="flex flex-col items-center gap-2 rounded-2xl border border-dashed border-line bg-panel px-4 py-14 text-center">
                    <Disc3 className="size-6 text-faint" />
                    <p className="text-sm font-medium text-ink">Автор ещё не загрузил версии</p>
                    <p className="max-w-xs text-xs text-faint">
                        Обновите страницу чуть позже — здесь появится плеер с волной и комментариями.
                    </p>
                </div>
            ) : (
                <div className="flex flex-col gap-2">
                    {room.versions.map((v) => (
                        <div
                            key={v.id}
                            className="flex items-center justify-between rounded-[10px] border border-line bg-panel px-4 py-3 text-sm"
                        >
                            <span className="font-mono text-ink">
                                [V.{String(v.version_number).padStart(2, "0")}] {v.display_name}
                            </span>
                            <span className="font-mono text-xs text-faint">{v.processing_status}</span>
                        </div>
                    ))}
                </div>
            )}
        </div>
    );
}
