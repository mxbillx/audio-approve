"use client";

import { useEffect, useRef, useState, type DragEvent, type FormEvent } from "react";
import { FileAudio, Upload, X } from "lucide-react";
import { Button } from "@/shared/components/desktop/button";
import { ErrorNote } from "@/shared/components/desktop/error-note";
import { Input } from "@/shared/components/desktop/input";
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

export function UploadVersionModal({ roomId, open, onClose }: Props) {
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [file, setFile] = useState<File | null>(null);
    const [displayName, setDisplayName] = useState("");
    const [isDragging, setIsDragging] = useState(false);
    const [localError, setLocalError] = useState<string | null>(null);

    const { mutateAsync, isPending, progress, reset } = useUploadVersionMutation(roomId);

    const handleClose = () => {
        if (isPending) return;
        setFile(null);
        setDisplayName("");
        setLocalError(null);
        setIsDragging(false);
        reset();
        onClose();
    };

    useEffect(() => {
        if (!open) return;
        const onKeyDown = (e: KeyboardEvent) => {
            if (e.key === "Escape" && !isPending) {
                handleClose();
            }
        };
        window.addEventListener("keydown", onKeyDown);
        return () => window.removeEventListener("keydown", onKeyDown);
    });

    if (!open) return null;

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

    const handleDrop = (e: DragEvent<HTMLDivElement>) => {
        e.preventDefault();
        setIsDragging(false);
        if (isPending) return;
        handleSelectFile(e.dataTransfer.files?.[0]);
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

    return (
        <div
            className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-xs"
            onClick={handleClose}
        >
            <div
                role="dialog"
                aria-modal="true"
                aria-labelledby="upload-version-title"
                className="w-full max-w-md rounded-2xl border border-line bg-bg p-6 shadow-2xl"
                onClick={(e) => e.stopPropagation()}
            >
                <div className="flex items-start justify-between gap-4">
                    <div>
                        <p className="font-sans text-[10px] font-bold uppercase tracking-[0.08em] text-decorative">
                            Новая версия
                        </p>
                        <h2
                            id="upload-version-title"
                            className="mt-1 font-display text-[20px] font-bold tracking-tight text-ink"
                        >
                            Загрузить трек
                        </h2>
                    </div>

                    <button
                        type="button"
                        onClick={handleClose}
                        disabled={isPending}
                        aria-label="Закрыть"
                        className="flex size-8 cursor-pointer items-center justify-center rounded-lg border border-line bg-panel text-faint transition-colors hover:text-ink disabled:opacity-40"
                    >
                        <X className="size-4" />
                    </button>
                </div>
                <form onSubmit={handleSubmit} className="mt-5 flex flex-col gap-4">
                    <input
                        ref={fileInputRef}
                        type="file"
                        accept={AUDIO_FILE_ACCEPT}
                        className="hidden"
                        onChange={(e) => handleSelectFile(e.target.files?.[0])}
                    />

                    {!file ? (
                        <div
                            onDragOver={(e) => {
                                e.preventDefault();
                                setIsDragging(true);
                            }}
                            onDragLeave={() => setIsDragging(false)}
                            onDrop={handleDrop}
                            onClick={() => fileInputRef.current?.click()}
                            className={`flex cursor-pointer flex-col items-center gap-2.5 rounded-2xl border border-dashed px-5 py-8 text-center transition-colors ${isDragging
                                ? "border-decorative-accent bg-panel-active"
                                : "border-line bg-panel/50 hover:border-faint/60 hover:bg-panel/80"
                                }`}
                        >
                            <span className="flex size-10 items-center justify-center rounded-xl border border-line bg-bg text-decorative-accent">
                                <Upload className="size-5" />
                            </span>
                            <div>
                                <p className="text-[13px] font-semibold text-ink">
                                    Перетащите аудиофайл сюда или нажмите для выбора
                                </p>
                                <p className="mt-1 text-[11px] text-faint">
                                    WAV, FLAC, AIFF, MP3, M4A, OGG или AAC
                                </p>
                            </div>
                        </div>
                    ) : (
                        <div className="flex items-center justify-between gap-3 rounded-xl border border-line bg-panel/70 p-3.5">
                            <div className="flex min-w-0 items-center gap-3">
                                <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-bg text-decorative-accent">
                                    <FileAudio className="size-4" />
                                </span>
                                <div className="min-w-0">
                                    <p className="truncate text-[13px] font-semibold text-ink">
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
                                    className="shrink-0 cursor-pointer rounded-lg px-2 py-1 text-[11px] font-medium text-faint transition-colors hover:bg-bg hover:text-ink"
                                >
                                    Заменить
                                </button>
                            )}
                        </div>
                    )}

                    <Input
                        label="Название версии"
                        type="text"
                        value={displayName}
                        onChange={(e) => setDisplayName(e.target.value)}
                        placeholder="Например: Master v2 или Mix после правок"
                        disabled={isPending}
                        autoComplete="off"
                        className="h-10 bg-panel/60 text-[13px]"
                    />

                    {isPending && (
                        <div className="flex flex-col gap-1.5">
                            <div className="flex items-center justify-between text-[11px] font-medium">
                                <span className="text-faint">
                                    {progress < 100
                                        ? "Загружаем файл в хранилище..."
                                        : "Запускаем обработку трека..."}
                                </span>
                                <span className="font-mono font-semibold text-decorative-accent">
                                    {progress}%
                                </span>
                            </div>
                            <div className="h-1.5 w-full overflow-hidden rounded-full bg-panel">
                                <div
                                    className="h-full rounded-full bg-accent transition-all duration-200"
                                    style={{ width: `${progress}%` }}
                                />
                            </div>
                        </div>
                    )}

                    {localError && <ErrorNote text={localError} />}

                    <div className="mt-1 flex items-center justify-end gap-2.5">
                        <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            onClick={handleClose}
                            disabled={isPending}
                            className="h-10 border border-line bg-panel/60 px-4"
                        >
                            Отмена
                        </Button>
                        <Button
                            type="submit"
                            variant="accent"
                            size="sm"
                            disabled={!file || isPending}
                            className="h-10 px-5"
                        >
                            <Upload className="size-3.5" />
                            <span>{isPending ? `Загрузка ${progress}%` : "Загрузить"}</span>
                        </Button>
                    </div>
                </form>
            </div>
        </div>
    );
}
