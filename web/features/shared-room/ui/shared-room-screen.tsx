"use client";

import { useCallback, useMemo, useState } from "react";
import Link from "next/link";
import { ArrowLeft, Disc3, Snowflake } from "lucide-react";
import { api } from "@/shared/api/client";
import { routes } from "@/shared/config/routes";
import { Button } from "@/shared/components/button";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";
import {
    useCreateCommentMutation,
    useSharedRoomQuery,
} from "../api/queries";
import {
    readGuestToken,
    resolveSharedRoomState,
    useSharedRoomStore,
} from "../model/use-shared-room-store";
import {
    useVersionStreamQuery,
    useVersionWaveformQuery,
} from "@/features/player/api/queries";
import { buildWaveformMarkers } from "@/features/player/model/cluster-markers";
import { usePlayerStore } from "@/features/player/model/player-store";
import { PasswordGate } from "./password-gate";
import { DesktopSharedRoom } from "./desktop/shared-room-view";
import { MobileSharedRoom } from "./mobile/shared-room-view";

type Props = {
    slug: string;
};

export function SharedRoomScreen({ slug }: Props) {
    const isDesktop = useIsDesktop();

    const tokenInStore = useSharedRoomStore((s) => s.tokensBySlug[slug]);
    const activeVersionId = useSharedRoomStore((s) => s.activeVersionId);
    const setActiveVersionId = useSharedRoomStore((s) => s.setActiveVersionId);

    const [activeCommentId, setActiveCommentId] = useState<string | null>(null);

    const ownerToken = api.getAccessToken();
    const guestToken = tokenInStore !== undefined ? tokenInStore : readGuestToken(slug);
    const activeBearerToken = ownerToken ?? guestToken;

    const roomQuery = useSharedRoomQuery(slug, activeBearerToken);
    const createCommentMutation = useCreateCommentMutation(slug, activeBearerToken);

    const state = resolveSharedRoomState({
        data: roomQuery.data,
        error: roomQuery.error,
        isLoading: roomQuery.isLoading,
    });

    const readyVersions = useMemo(() => {
        if (state.status !== "ready") return [];
        return [...state.room.versions]
            .filter((v) => v.processing_status === "ready")
            .sort((a, b) => b.version_number - a.version_number);
    }, [state]);

    const activeVersion = useMemo(() => {
        if (readyVersions.length === 0) return null;
        return (
            readyVersions.find((v) => v.id === activeVersionId) ?? readyVersions[0]
        );
    }, [readyVersions, activeVersionId]);

    useVersionStreamQuery({
        versionId: activeVersion?.id ?? null,
        durationMs: activeVersion?.duration_ms,
        bearerToken: activeBearerToken,
    });

    const waveformQuery = useVersionWaveformQuery(
        activeVersion?.id ?? null,
        activeBearerToken
    );

    const duration = usePlayerStore((s) => s.duration);
    const seek = usePlayerStore((s) => s.seek);

    const bindScreenCleanup = useCallback((node: HTMLDivElement | null) => {
        if (!node) return;
        return () => {
            usePlayerStore.getState().reset();
        };
    }, []);

    if (isDesktop === null || state.status === "loading") {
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
                <div className="flex size-10 items-center justify-center rounded-xl bg-panel text-faint">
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

    if (readyVersions.length === 0 || !activeVersion) {
        return (
            <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-4 py-8">
                <header className="flex items-start justify-between gap-3 border-b border-line pb-4">
                    <div>
                        <p className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative">
                            Аудиоревью
                        </p>
                        <h1 className="mt-1 font-display text-[26px] font-bold text-ink">
                            {room.title}
                        </h1>
                    </div>
                    {ownerToken && (
                        <Link
                            href={routes.rooms()}
                            className="inline-flex items-center gap-1.5 text-[13px] font-medium text-decorative-accent hover:text-ink"
                        >
                            <ArrowLeft className="size-4" />
                            <span>Проекты</span>
                        </Link>
                    )}
                </header>

                <div className="flex flex-col items-center gap-2 rounded-2xl border border-dashed border-line bg-panel px-4 py-14 text-center">
                    <Disc3 className="size-6 text-faint" />
                    <p className="text-sm font-medium text-ink">
                        Автор ещё не загрузил версии (или трек ещё обрабатывается)
                    </p>
                    <p className="max-w-xs text-xs text-faint">
                        Обновите страницу чуть позже — здесь появится плеер с волной и комментариями.
                    </p>
                </div>
            </div>
        );
    }

    const versionComments = room.comments.filter(
        (c) => c.version_id === activeVersion.id
    );
    const effectiveDurationSec =
        duration > 0 ? duration : (activeVersion.duration_ms ?? 0) / 1000;

    const markers = buildWaveformMarkers(
        versionComments,
        effectiveDurationSec,
        activeCommentId
    );

    const viewProps = {
        room,
        readyVersions,
        activeVersion,
        versionComments,
        waveform: waveformQuery.data,
        markers,
        activeCommentId,
        isAuthenticated: Boolean(ownerToken),
        isSubmittingComment: createCommentMutation.isPending,
        onSelectVersion: setActiveVersionId,
        onSelectComment: (commentId: string, timestampMs: number) => {
            setActiveCommentId(commentId);
            seek(timestampMs / 1000);
        },
        onSubmitComment: async (payload: {
            timestampMs: number;
            body: string;
            guestName?: string;
            parentId?: string | null;
        }) => {
            await createCommentMutation.mutateAsync({
                version_id: activeVersion.id,
                timestamp_ms: payload.timestampMs,
                body: payload.body,
                ...(payload.parentId ? { parent_id: payload.parentId } : {}),
                ...(payload.guestName ? { guest_name: payload.guestName } : {}),
            });
        },
    };

    const roomThemeAttr =
        room.theme && room.theme !== "light" ? room.theme : undefined;

    return (
        <div
            ref={bindScreenCleanup}
            data-theme={roomThemeAttr}
            className="min-h-dvh w-full bg-bg text-ink"
        >
            {isDesktop ? (
                <DesktopSharedRoom {...viewProps} />
            ) : (
                <MobileSharedRoom {...viewProps} />
            )}
        </div>
    );

}
