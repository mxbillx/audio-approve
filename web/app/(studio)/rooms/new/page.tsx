"use client";

import { useRouter } from "next/navigation";
import type { CreateRoomRequest } from "@/features/rooms/api/contracts";
import { useCreateRoomMutation } from "@/features/rooms/api/queries";
import { mapRoomError } from "@/features/rooms/model/errors";
import { CreateRoomForm as DesktopCreateForm } from "@/features/rooms/ui/desktop/component/create-room-form";
import { CreateRoomForm as MobileCreateForm } from "@/features/rooms/ui/mobile/component/create-room-form";
import { ErrorNote as DesktopErrorNote } from "@/shared/components/desktop/error-note";
import { ErrorNote as MobileErrorNote } from "@/shared/components/mobile/error-note";
import { routes } from "@/shared/config/routes";
import { useIsDesktop } from "@/shared/hooks/use-is-desktop";

export default function CreateRoomPage() {
    const router = useRouter();
    const isDesktop = useIsDesktop();
    const createMutation = useCreateRoomMutation();

    const handleSubmit = async (payload: CreateRoomRequest) => {
        try {
            const created = await createMutation.mutateAsync(payload);
            router.replace(routes.roomDetail(created.id));
        } catch {
            // Ошибка отобразится через createMutation.error
        }
    };

    const handleBack = () => {
        createMutation.reset();
        router.push(routes.rooms());
    };

    if (isDesktop === null) return null;

    return isDesktop ? (
        <>
            {createMutation.error && (
                <DesktopErrorNote text={mapRoomError(createMutation.error)} />
            )}
            <DesktopCreateForm
                isSubmitting={createMutation.isPending}
                onBack={handleBack}
                onSubmit={handleSubmit}
            />
        </>
    ) : (
        <>
            {createMutation.error && (
                <MobileErrorNote text={mapRoomError(createMutation.error)} />
            )}
            <MobileCreateForm
                isSubmitting={createMutation.isPending}
                onBack={handleBack}
                onSubmit={handleSubmit}
            />
        </>
    );
}
