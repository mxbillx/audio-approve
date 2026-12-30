"use client";

import { useState, type SubmitEvent } from "react";
import { ArrowLeft, Trash2 } from "lucide-react";
import { Button } from "@/shared/components/mobile/button";
import { ErrorNote } from "@/shared/components/mobile/error-note";
import { Input } from "@/shared/components/mobile/input";
import { OptionCard } from "@/shared/components/mobile/option-card";
import { PasswordInput } from "@/shared/components/mobile/password-input";
import { appTextMobile } from "@/shared/styles/typography";
import {
    APP_THEMES,
    type AppTheme,
} from "@/features/settings/model/use-settings-store";
import type { AccessMode, RoomDetail } from "../../api/contracts";
import { useDeleteRoomMutation, useUpdateRoomMutation } from "../../api/queries";
import { ACCESS_OPTIONS } from "../../model/create-room-form";
import { validateUpdateRoom } from "../../model/edit-room-form";
import { mapRoomError } from "../../model/errors";
import { ThemeCard } from "@/shared/components/mobile/theme-card";

type Props = {
    room: RoomDetail;
    onBack: () => void;
    onSaved: () => void;
    onDeleted: () => void;
};

export function MobileRoomEdit({ room, onBack, onSaved, onDeleted }: Props) {
    const [title, setTitle] = useState(room.title);
    const [accessMode, setAccessMode] = useState<AccessMode>(room.access_mode);
    const [password, setPassword] = useState("");
    const [theme, setTheme] = useState<AppTheme>(room.theme ?? "light");
    const [localError, setLocalError] = useState<string | null>(null);
    const [confirmDelete, setConfirmDelete] = useState(false);

    const updateMutation = useUpdateRoomMutation(room.id);
    const deleteMutation = useDeleteRoomMutation();

    const handleSubmit = async (e: SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        setLocalError(null);

        const result = validateUpdateRoom(room, title, accessMode, password);
        if ("error" in result) {
            setLocalError(result.error);
            return;
        }

        const payload = {
            ...result.payload,
            ...(theme !== room.theme ? { theme } : {}),
        };

        try {
            await updateMutation.mutateAsync(payload);
            onSaved();
        } catch {
            // Ошибка отобразится через updateMutation.error
        }
    };

    const handleDelete = async () => {
        try {
            await deleteMutation.mutateAsync(room.id);
            onDeleted();
        } catch {
            // Ошибка отобразится через deleteMutation.error
        }
    };

    const serverError = updateMutation.error ?? deleteMutation.error;
    const isBusy = updateMutation.isPending || deleteMutation.isPending;

    return (
        <div className="flex flex-col gap-6">
            <div>
                <button
                    type="button"
                    onClick={onBack}
                    disabled={isBusy}
                    className="-ml-2 inline-flex min-h-10 items-center gap-1.5 px-2 text-[13px] font-medium text-nav-muted active:text-ink disabled:opacity-45"
                >
                    <ArrowLeft className="size-4" />
                    <span>Назад к проекту</span>
                </button>
                <p className={`${appTextMobile.eyebrow} mt-2`}>Настройки</p>
                <h1 className="mt-1 font-sans text-[26px] font-bold leading-tight tracking-tight text-ink">
                    Редактирование
                </h1>
            </div>

            <form onSubmit={handleSubmit} className="flex flex-col gap-4">
                <Input
                    label="Название проекта"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    disabled={isBusy}
                    className="h-12 bg-panel/60 text-[15px]"
                />

                <div className="flex flex-col gap-2">
                    <span className="text-[12px] font-medium text-faint">
                        Оформление комнаты
                    </span>
                    <div className="grid grid-cols-2 gap-2.5">
                        {APP_THEMES.map((id) => (
                            <ThemeCard
                                key={id}
                                id={id}
                                selected={theme === id}
                                disabled={isBusy}
                                onSelect={setTheme}
                            />
                        ))}
                    </div>
                </div>

                <div className="flex flex-col gap-2">
                    <span className="text-[12px] font-medium text-faint">Уровень доступа</span>
                    <div className="flex flex-col gap-2">
                        {ACCESS_OPTIONS.map((opt) => (
                            <OptionCard
                                key={opt.value}
                                title={opt.title}
                                hint={opt.hint}
                                active={accessMode === opt.value}
                                disabled={isBusy}
                                onClick={() => setAccessMode(opt.value)}
                            />
                        ))}
                    </div>
                </div>

                {accessMode === "password" && (
                    <PasswordInput
                        label={
                            room.access_mode === "password"
                                ? "Новый пароль (оставьте пустым, чтобы не менять)"
                                : "Пароль для входа в комнату"
                        }
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        placeholder="Минимум 4 символа"
                        disabled={isBusy}
                        className="h-12 bg-panel/60 text-[15px]"
                    />
                )}

                {localError && <ErrorNote text={localError} />}
                {serverError && <ErrorNote text={mapRoomError(serverError)} />}

                <div className="flex flex-col gap-2.5 pt-2">
                    <Button
                        type="submit"
                        variant="accent"
                        size="md"
                        disabled={isBusy}
                        className="h-12 w-full"
                    >
                        {updateMutation.isPending ? "Сохраняем..." : "Сохранить изменения"}
                    </Button>
                    <Button
                        type="button"
                        variant="ghost"
                        size="md"
                        onClick={onBack}
                        disabled={isBusy}
                        className="h-11 w-full border border-line bg-panel/60 text-faint"
                    >
                        Отмена
                    </Button>
                </div>
            </form>

            {/* Опасная зона */}
            <div className="mt-2 rounded-2xl border border-status-rejected-ink/25 bg-status-rejected-bg/40 p-4">
                <p className="text-[13px] font-bold text-ink">Удаление проекта</p>
                <p className="mt-1 text-[12px] leading-relaxed text-faint">
                    Комната, все версии и комментарии будут удалены навсегда.
                </p>

                {!confirmDelete ? (
                    <button
                        type="button"
                        disabled={isBusy}
                        onClick={() => setConfirmDelete(true)}
                        className="mt-3 inline-flex h-10 items-center gap-1.5 rounded-[10px] border border-status-rejected-ink/30 bg-bg px-3.5 text-[12px] font-semibold text-status-rejected-ink active:opacity-80"
                    >
                        <Trash2 className="size-3.5" />
                        <span>Удалить проект</span>
                    </button>
                ) : (
                    <div className="mt-3 flex items-center gap-2">
                        <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => void handleDelete()}
                            className="inline-flex h-10 flex-1 items-center justify-center rounded-[10px] bg-status-rejected-ink px-3.5 text-[12px] font-semibold text-white disabled:opacity-50"
                        >
                            {deleteMutation.isPending ? "Удаляем..." : "Да, удалить"}
                        </button>
                        <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => setConfirmDelete(false)}
                            className="inline-flex h-10 items-center justify-center rounded-[10px] bg-bg px-3.5 text-[12px] font-medium text-ink"
                        >
                            Отмена
                        </button>
                    </div>
                )}
            </div>
        </div>
    );
}
