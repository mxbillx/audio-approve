"use client";

import { Suspense, use } from "react";
import { ArrowLeft } from "lucide-react";
import { useRouter } from "next/navigation";
import { AuthGuard } from "@/features/auth/ui/auth-guard";
import { useRoomDetailQuery } from "@/features/rooms/api/queries";
import { mapRoomError } from "@/features/rooms/model/errors";
import { DesktopRoomEdit } from "@/features/rooms/ui/desktop/room-edit";
import { MobileRoomEdit } from "@/features/rooms/ui/mobile/room-edit";
import { ErrorNote as DesktopErrorNote } from "@/shared/components/desktop/error-note";
import { ErrorNote as MobileErrorNote } from "@/shared/components/mobile/error-note";
import { routes } from "@/shared/config/routes";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";

type PageProps = {
    params: Promise<{ roomId: string }>;
};

function RoomEditContent({ params }: PageProps) {
    const { roomId } = use(params);
    const router = useRouter();
    const isDesktop = useIsDesktop();
    const detailQuery = useRoomDetailQuery(roomId);

    const handleBack = () => router.push(routes.roomDetail(roomId));

    if (isDesktop === null) {
        return <div className="min-h-dvh bg-bg" />;
    }

    return (
        <AuthGuard>
            {() => {
                if (detailQuery.isLoading) {
                    return (
                        <div className="flex min-h-dvh items-center justify-center bg-bg text-[13px] text-faint">
                            Загружаем настройки...
                        </div>
                    );
                }

                if (detailQuery.isError || !detailQuery.data) {
                    return (
                        <div className="min-h-dvh bg-bg text-ink">
                            <div
                                className={`mx-auto flex w-full flex-col gap-5 ${isDesktop
                                    ? "max-w-4xl px-8 py-10"
                                    : "max-w-lg px-5 pt-5 pb-10"
                                    }`}
                            >
                                <button
                                    type="button"
                                    onClick={() => router.push(routes.rooms())}
                                    className="inline-flex w-fit cursor-pointer items-center gap-1.5 text-[13px] font-medium text-nav-muted hover:text-ink"
                                >
                                    <ArrowLeft className="size-4" />
                                    <span>Проекты</span>
                                </button>
                                {isDesktop ? (
                                    <DesktopErrorNote
                                        text={mapRoomError(detailQuery.error)}
                                    />
                                ) : (
                                    <MobileErrorNote
                                        text={mapRoomError(detailQuery.error)}
                                    />
                                )}
                            </div>
                        </div>
                    );
                }

                return (
                    <div className="min-h-dvh bg-bg text-ink">
                        <div
                            className={`mx-auto flex w-full flex-col ${isDesktop
                                ? "max-w-4xl px-8 py-10"
                                : "max-w-lg px-5 pt-5 pb-10"
                                }`}
                        >
                            {isDesktop ? (
                                <DesktopRoomEdit
                                    room={detailQuery.data}
                                    onBack={handleBack}
                                    onSaved={handleBack}
                                    onDeleted={() => router.replace(routes.rooms())}
                                />
                            ) : (
                                <MobileRoomEdit
                                    room={detailQuery.data}
                                    onBack={handleBack}
                                    onSaved={handleBack}
                                    onDeleted={() => router.replace(routes.rooms())}
                                />
                            )}
                        </div>
                    </div>
                );
            }}
        </AuthGuard>
    );
}

export default function RoomEditPage({ params }: PageProps) {
    return (
        <Suspense
            fallback={
                <div className="flex min-h-dvh items-center justify-center bg-bg text-[13px] text-faint">
                    Загружаем настройки...
                </div>
            }
        >
            <RoomEditContent params={params} />
        </Suspense>
    );
}
