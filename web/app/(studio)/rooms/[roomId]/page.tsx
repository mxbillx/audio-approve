"use client";

import { Suspense, use } from "react";
import { ArrowLeft } from "lucide-react";
import { useRouter } from "next/navigation";
import { useRoomDetailQuery } from "@/features/rooms/api/queries";
import { mapRoomError } from "@/features/rooms/model/errors";
import { RoomDetail as DesktopRoomDetail } from "@/features/rooms/ui/desktop/room-detail";
import { RoomDetail as MobileRoomDetail } from "@/features/rooms/ui/mobile/room-detail";
import { ErrorNote as DesktopErrorNote } from "@/shared/components/desktop/error-note";
import { ErrorNote as MobileErrorNote } from "@/shared/components/mobile/error-note";
import { routes } from "@/shared/config/routes";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";

type PageProps = {
    params: Promise<{ roomId: string }>;
};

function RoomDetailContent({ params }: PageProps) {
    const { roomId } = use(params);
    const router = useRouter();
    const isDesktop = useIsDesktop();
    const detailQuery = useRoomDetailQuery(roomId);

    const handleBack = () => router.push(routes.rooms());

    if (isDesktop === null) return null;

    if (detailQuery.isError) {
        return (
            <div className="flex flex-col gap-5">
                <button
                    type="button"
                    onClick={handleBack}
                    className="inline-flex w-fit cursor-pointer items-center gap-1.5 text-[13px] font-medium text-nav-muted transition-colors hover:text-ink"
                >
                    <ArrowLeft className="size-4" />
                    <span>Проекты</span>
                </button>

                {isDesktop ? (
                    <DesktopErrorNote text={mapRoomError(detailQuery.error)} />
                ) : (
                    <MobileErrorNote text={mapRoomError(detailQuery.error)} />
                )}
            </div>
        );
    }

    return isDesktop ? (
        <DesktopRoomDetail
            room={detailQuery.data ?? null}
            isLoading={detailQuery.isLoading}
            onBack={handleBack}
        />
    ) : (
        <MobileRoomDetail
            room={detailQuery.data ?? null}
            isLoading={detailQuery.isLoading}
            onBack={handleBack}
        />
    );
}

export default function RoomDetailPage({ params }: PageProps) {
    return (
        <Suspense
            fallback={
                <div className="py-12 text-center text-[13px] text-faint">
                    Загружаем проект...
                </div>
            }
        >
            <RoomDetailContent params={params} />
        </Suspense>
    );
}
