import { ArrowLeft, Copy, Check, Disc3, Upload } from "lucide-react";
import { useState } from "react";
import { Button } from "@/shared/components/button";
import type { RoomDetail as RoomDetailType } from "../api/contracts";
import { buildAbsoluteUrl, routes } from "@/shared/config/routes";

type Props = {
    room: RoomDetailType | null;
    isLoading: boolean;
    onBack: () => void;
};

export function RoomDetail({ room, isLoading, onBack }: Props) {
    const [copied, setCopied] = useState(false);

    const handleCopySlug = () => {
        if (!room) return;
        void navigator.clipboard.writeText(buildAbsoluteUrl(routes.roomShare(room.share_slug)));
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    if (isLoading || !room) {
        return (
            <div className="flex flex-col gap-4">
                <button
                    type="button"
                    onClick={onBack}
                    className="inline-flex w-fit items-center gap-1.5 text-xs text-faint hover:text-ink"
                >
                    <ArrowLeft className="size-3.5" />
                    К списку комнат
                </button>
                <div className="rounded-[10px] border border-white/10 bg-bg px-4 py-10 text-center text-sm text-faint">
                    Загружаем комнату...
                </div>
            </div>
        );
    }

    return (
        <div className="flex flex-col gap-5">
            <div className="flex items-start justify-between gap-3">
                <div className="flex items-start gap-3">
                    <button
                        type="button"
                        onClick={onBack}
                        className="mt-0.5 inline-flex size-8 shrink-0 items-center justify-center rounded-lg border border-white/10 text-faint transition-colors hover:border-white/25 hover:text-ink"
                        aria-label="К списку комнат"
                    >
                        <ArrowLeft className="size-4" />
                    </button>
                    <div>
                        <h1 className="text-lg font-medium text-ink">{room.title}</h1>
                        <div className="mt-1 flex flex-wrap items-center gap-2 font-mono text-xs text-faint">
                            <span>mode: {room.access_mode}</span>
                            <span>•</span>
                            <span>tier: {room.plan_tier}</span>
                            <span>•</span>
                            <span>slug: {room.share_slug}</span>
                        </div>
                    </div>
                </div>

                <Button variant="ghost" onClick={handleCopySlug}>
                    {copied ? <Check className="size-4" /> : <Copy className="size-4" />}
                    {copied ? "Скопировано" : "Ссылка"}
                </Button>
            </div>

            {/* Пустое состояние для versions: [] */}
            {room.versions.length === 0 ? (
                <div className="flex flex-col items-center gap-3 rounded-[10px] border border-dashed border-white/15 bg-bg px-4 py-12 text-center">
                    <Disc3 className="size-6 text-faint" />
                    <div>
                        <p className="text-sm font-medium text-ink">В комнате пока нет версий трека</p>
                        <p className="mt-1 max-w-sm text-xs text-faint">
                            Здесь появятся слоты A / B / C / D с волной и таймкод-комментариями.
                        </p>
                    </div>
                    <Button disabled className="mt-1 opacity-60">
                        <Upload className="size-4" />
                        Загрузить версию (скоро)
                    </Button>
                </div>
            ) : (
                <div className="flex flex-col gap-2">
                    {room.versions.map((v) => (
                        <div
                            key={v.id}
                            className="flex items-center justify-between rounded-[10px] border border-white/10 bg-bg px-4 py-3 text-sm"
                        >
                            <span className="font-mono text-ink">
                                [{v.position}] {v.display_name || v.slot_label}
                            </span>
                            <span className="font-mono text-xs text-faint">{v.processing_status}</span>
                        </div>
                    ))}
                </div>
            )}
        </div>
    );
}
