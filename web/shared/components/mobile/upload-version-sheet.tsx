"use client";

import { useEffect, useRef, useState, type FormEvent, type TouchEvent } from "react";
import { FileAudio, Upload, X } from "lucide-react";
import { Button } from "@/shared/components/mobile/button";
import { ErrorNote } from "@/shared/components/mobile/error-note";
import { Input } from "@/shared/components/mobile/input";
import { formatFileSize } from "@/features/rooms/model/format";
import { useUploadVersionMutation } from "@/features/versions/api/queries";
import { mapVersionError } from "@/features/versions/model/errors";
import {
    AUDIO_FILE_ACCEPT,
    isAllowedAudioFile,
    stripFileExtension,
} from "@/features/versions/model/validation";

type Props = {
    roomId: string;
    open: boolean;
    onClose: () => void;
};

const CLOSE_THRESHOLD_PX = 90;

export function UploadVersionSheet({ roomId, open, onClose }: Props) {
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [file, setFile] = useState<File | null>(null);
    const [displayName, setDisplayName] = useState("");
    const [localError, setLocalError] = useState<string | null>(null);

    // Состояние для свайпа вниз
    const [dragY, setDragY] = useState(0);
    const [isDragging, setIsDragging] = useState(false);
    const touchStartYRef = useRef<number | null>(null);
    const touchStartTimeRef = useRef<number>(0);

    const { mutateAsync, isPending, progress, reset } = useUploadVersionMutation(roomId);

    // Блокируем скролл страницы под шитом, пока он открыт
    useEffect(() => {
        if (!open) return;
        const prevOverflow = document.body.style.overflow;
        document.body.style.overflow = "hidden";
        return () => {
            document.body.style.overflow = prevOverflow;
        };
    }, [open]);

    if (!open) return null;

    const handleClose = () => {
        if (isPending) return;
        setFile(null);
        setDisplayName("");
        setLocalError(null);
        setDragY(0);
        setIsDragging(false);
        reset();
        onClose();
    };

    const handleTouchStart = (e: TouchEvent<HTMLDivElement>) => {
        if (isPending) return;
        // Не перехватываем касание внутри текстового инпута
        const target = e.target as HTMLElement;
        if (target.closest("input, textarea, select")) return;

        touchStartYRef.current = e.touches[0].clientY;
        touchStartTimeRef.current = Date.now();
        setIsDragging(true);
    };

    const handleTouchMove = (e: TouchEvent<HTMLDivElement>) => {
        if (touchStartYRef.current === null || isPending) return;
        const deltaY = e.touches[0].clientY - touchStartYRef.current;
        // Тянем только вниз (вверх не даём отрывать шит от низа экрана)
        setDragY(deltaY > 0 ? deltaY : 0);
    };

    const handleTouchEnd = () => {
        if (touchStartYRef.current === null) return;
        const elapsed = Date.now() - touchStartTimeRef.current;
        const velocity = dragY / Math.max(elapsed, 1);

        touchStartYRef.current = null;
        setIsDragging(false);

        // Закрываем, если протащили дальше 90px или сделали быстрый свайп вниз
        if (dragY > CLOSE_THRESHOLD_PX || (dragY > 35 && velocity > 0.45)) {
            handleClose();
        } else {
            setDragY(0);
        }
    };

    const handleSelectFile = (selected: File | undefined) => {
        if (!selected) return;
        setLocalError(null);
        reset();

        if (!isAllowedAudioFile(selected.name)) {
            setLocalError(
                "Неподдерживаемый формат. Выберите WAV, FLAC, AIFF, MP3, M4A, OGG или AAC."
            );
            return;
        }

        setFile(selected);
        if (!displayName.trim()) {
            setDisplayName(stripFileExtension(selected.name));
        }
    };

    const handleSubmit = async (e: FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        if (!file || isPending) return;
        setLocalError(null);

        try {
            await mutateAsync({
                file,
                displayName: displayName.trim() || stripFileExtension(file.name),
            });
            handleClose();
        } catch (err) {
            setLocalError(mapVersionError(err));
        }
    };

    const backdropOpacity = Math.max(0.15, 0.6 * (1 - dragY / 320));
    return (
        <div
            className="fixed inset-0 z-50 flex items-end justify-center backdrop-blur-xs transition-colors"
            style={{ backgroundColor: `rgba(0, 0, 0, ${backdropOpacity})` }}
            onClick={handleClose}
        >
            <div
                role="dialog"
                aria-modal="true"
                aria-labelledby="mobile-upload-version-title"
                onTouchStart={handleTouchStart}
                onTouchMove={handleTouchMove}
                onTouchEnd={handleTouchEnd}
                style={{
                    transform: `translateY(${dragY}px)`,
                    transition: isDragging
                        ? "none"
                        : "transform 240ms cubic-bezier(0.22, 1, 0.36, 1)",
                }}
                className="w-full max-w-lg touch-none rounded-t-3xl border-t border-line bg-bg px-5 pt-2 pb-[calc(1.25rem+env(safe-area-inset-bottom))] shadow-2xl"
                onClick={(e) => e.stopPropagation()}
            >
                {/* Зона захвата (ручка + шапка) */}
                <div className="cursor-grab py-2 active:cursor-grabbing">
                    <div className="mx-auto mb-3 h-1.5 w-11 rounded-full bg-faint/35" />

                    <div className="flex items-start justify-between gap-3">
                        <div>
                            <p className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative">
                                Новая версия
                            </p>
                            <h2
                                id="mobile-upload-version-title"
                                className="mt-0.5 font-display text-[22px] font-bold leading-tight text-ink"
                            >
                                Загрузить трек
                            </h2>
                        </div>

                        <button
                            type="button"
                            onClick={handleClose}
                            disabled={isPending}
                            aria-label="Закрыть"
                            className="flex size-9 items-center justify-center rounded-full border border-line bg-panel text-faint active:text-ink disabled:opacity-40"
                        >
                            <X className="size-4" />
                        </button>
                    </div>
                </div>

                <form onSubmit={handleSubmit} className="mt-3 flex flex-col gap-4">
                    <input
                        ref={fileInputRef}
                        type="file"
                        accept={AUDIO_FILE_ACCEPT}
                        className="hidden"
                        onChange={(e) => handleSelectFile(e.target.files?.[0])}
                    />

                    {!file ? (
                        <button
                            type="button"
                            onClick={() => fileInputRef.current?.click()}
                            className="flex flex-col items-center gap-2 rounded-2xl border border-dashed border-line bg-panel/60 px-4 py-7 text-center active:bg-panel-active"
                        >
                            <span className="flex size-10 items-center justify-center rounded-xl border border-line bg-bg text-decorative-accent">
                                <Upload className="size-5" />
                            </span>
                            <span className="text-[14px] font-semibold text-ink">
                                Выбрать аудиофайл
                            </span>
                            <span className="text-[11px] text-faint">
                                WAV, FLAC, AIFF, MP3, M4A, OGG или AAC
                            </span>
                        </button>
                    ) : (
                        <div className="flex items-center justify-between gap-3 rounded-2xl border border-line bg-panel/75 p-3.5">
                            <div className="flex min-w-0 items-center gap-3">
                                <span className="flex size-9 shrink-0 items-center justify-center rounded-xl bg-bg text-decorative-accent">
                                    <FileAudio className="size-4" />
                                </span>
                                <div className="min-w-0">
                                    <p className="truncate text-[14px] font-semibold text-ink">
                                        {file.name}
                                    </p>
                                    <p className="mt-0.5 font-mono text-[11px] text-faint">
                                        {formatFileSize(file.size)}
                                    </p>
                                </div>
                            </div>

                            {!isPending && (
                                <button
                                    type="button"
                                    onClick={() => {
                                        setFile(null);
                                        if (fileInputRef.current) fileInputRef.current.value = "";
                                    }}
                                    className="shrink-0 rounded-lg border border-line bg-bg px-2.5 py-1.5 text-[11px] font-semibold text-faint active:text-ink"
                                >
                                    Другой
                                </button>
                            )}
                        </div>
                    )}

                    <Input
                        label="Название версии"
                        type="text"
                        value={displayName}
                        onChange={(e) => setDisplayName(e.target.value)}
                        placeholder="Название версии"
                        autoComplete="off"
                        disabled={isPending}
                        className="h-12 bg-panel/60 text-[15px]"
                    />

                    {isPending && (
                        <div className="flex flex-col gap-1.5">
                            <div className="flex items-center justify-between text-[12px] font-medium">
                                <span className="text-faint">
                                    {progress < 100
                                        ? "Загружаем в хранилище..."
                                        : "Запускаем обработку..."}
                                </span>
                                <span className="font-mono font-semibold text-decorative-accent">
                                    {progress}%
                                </span>
                            </div>
                            <div className="h-2 w-full overflow-hidden rounded-full bg-panel">
                                <div
                                    className="h-full rounded-full bg-accent transition-all duration-200"
                                    style={{ width: `${progress}%` }}
                                />
                            </div>
                        </div>
                    )}

                    {localError && <ErrorNote text={localError} />}

                    <Button
                        type="submit"
                        variant="accent"
                        size="md"
                        disabled={!file || isPending}
                        className="mt-1 h-12 w-full"
                    >
                        <Upload className="size-4" />
                        <span>{isPending ? `Загрузка ${progress}%` : "Загрузить трек"}</span>
                    </Button>
                </form>
            </div>
        </div>
    );
}
