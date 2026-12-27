import { ArrowRight, FolderPlus, Lock, Globe, EyeOff, Snowflake } from "lucide-react";
import { Button } from "@/shared/components/button";
import type { AccessMode, Room } from "../api/contracts";

type Props = {
    rooms: Room[];
    isLoading: boolean;
    onCreateClick: () => void;
    onSelectRoom: (roomId: string) => void;
};

const ACCESS_LABELS: Record<AccessMode, { label: string; Icon: typeof Globe }> = {
    public: { label: "Публичная", Icon: Globe },
    password: { label: "По паролю", Icon: Lock },
    private: { label: "Приватная", Icon: EyeOff },
};

export function RoomsList({ rooms, isLoading, onCreateClick, onSelectRoom }: Props) {
    return (
        <div className="flex flex-col gap-4">
            <div className="flex items-center justify-between">
                <div>
                    <h1 className="text-lg font-medium text-ink">Комнаты</h1>
                    <p className="text-sm text-faint">Проекты для ревью и сравнения версий</p>
                </div>
                <Button onClick={onCreateClick}>
                    <FolderPlus className="size-4" />
                    Добавить комнату
                </Button>
            </div>

            {isLoading ? (
                <div className="rounded-[10px] border border-white/10 bg-bg px-4 py-8 text-center text-sm text-faint">
                    Загрузка комнат...
                </div>
            ) : rooms.length === 0 ? (
                <div className="flex flex-col items-center gap-3 rounded-[10px] border border-dashed border-white/15 bg-bg px-4 py-10 text-center">
                    <p className="text-sm text-ink">Пока нет ни одной комнаты</p>
                    <p className="max-w-xs text-xs text-faint">
                        Создайте первую комнату, чтобы загрузить версии трека и поделиться ссылкой.
                    </p>
                    <Button onClick={onCreateClick} className="mt-1">
                        <FolderPlus className="size-4" />
                        Создать комнату
                    </Button>
                </div>
            ) : (
                <div className="flex flex-col gap-2">
                    {rooms.map((room) => {
                        const access = ACCESS_LABELS[room.access_mode] ?? ACCESS_LABELS.public;
                        const AccessIcon = access.Icon;

                        return (
                            <button
                                key={room.id}
                                type="button"
                                onClick={() => onSelectRoom(room.id)}
                                className="group flex items-center justify-between rounded-[10px] border border-white/10 bg-bg px-4 py-3 text-left transition-colors hover:border-white/25"
                            >
                                <div className="min-w-0 pr-3">
                                    <div className="flex items-center gap-2">
                                        <span className="truncate font-medium text-ink">{room.title}</span>
                                        {room.access_status === "frozen" && (
                                            <span className="inline-flex items-center gap-1 rounded bg-white/5 px-1.5 py-0.5 font-mono text-[11px] text-faint">
                                                <Snowflake className="size-3" />
                                                frozen
                                            </span>
                                        )}
                                    </div>
                                    <div className="mt-1 flex items-center gap-3 font-mono text-xs text-faint">
                                        <span className="inline-flex items-center gap-1">
                                            <AccessIcon className="size-3" />
                                            {access.label}
                                        </span>
                                        <span>/{room.share_slug}</span>
                                    </div>
                                </div>
                                <ArrowRight className="size-4 shrink-0 text-faint transition-transform group-hover:translate-x-0.5 group-hover:text-ink" />
                            </button>
                        );
                    })}
                </div>
            )}
        </div>
    );
}
