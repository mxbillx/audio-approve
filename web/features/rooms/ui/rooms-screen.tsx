import { LogOut } from "lucide-react";
import type { User } from "@/features/auth/api/contracts";
import { ErrorNote } from "@/features/auth/ui/error-note"; // или общий shared/ui/error-note
import { Button } from "@/shared/components/button";
import { useRoomsFlow } from "../model/use-rooms-flow";
import { CreateRoomForm } from "./create-room-form";
import { RoomDetail } from "./room-detail";
import { RoomsList } from "./rooms-list";

type Props = {
    user: User;
    onLogout: () => void;
};

export function RoomsScreen({ user, onLogout }: Props) {
    const {
        view,
        rooms,
        isLoadingList,
        activeRoom,
        isLoadingDetail,
        isSubmitting,
        error,
        openList,
        openCreate,
        openRoom,
        submitCreate,
    } = useRoomsFlow();

    return (
        <div className="mx-auto flex w-full max-w-2xl flex-col gap-6 px-4 py-8">
            {/* Компактная шапка сессии */}
            <header className="flex items-center justify-between border-b border-white/10 pb-4">
                <div className="font-mono text-xs text-faint">
                    <span className="text-ink">{user.email}</span>
                    <span className="ml-2 rounded bg-white/5 px-1.5 py-0.5">{user.role}</span>
                </div>
                <Button variant="ghost" onClick={onLogout}>
                    <LogOut className="size-4" />
                    Выйти
                </Button>
            </header>

            {error && <ErrorNote text={error} />}

            {view.name === "list" && (
                <RoomsList
                    rooms={rooms}
                    isLoading={isLoadingList}
                    onCreateClick={openCreate}
                    onSelectRoom={openRoom}
                />
            )}

            {view.name === "create" && (
                <CreateRoomForm
                    isSubmitting={isSubmitting}
                    onBack={openList}
                    onSubmit={submitCreate}
                />
            )}

            {view.name === "detail" && (
                <RoomDetail
                    room={activeRoom}
                    isLoading={isLoadingDetail}
                    onBack={openList}
                />
            )}
        </div>
    );
}
