"use client";

import { useState, type SubmitEvent } from "react";
import { ArrowLeft, Trash2 } from "lucide-react";
import { Button } from "@/shared/components/desktop/button";
import { ErrorNote } from "@/shared/components/desktop/error-note";
import { Input } from "@/shared/components/desktop/input";
import { OptionCard } from "@/shared/components/desktop/option-card";
import { PasswordInput } from "@/shared/components/desktop/password-input";
import { appTextDesktop } from "@/shared/styles/typography";
import {
    APP_THEMES,
    type AppTheme,
} from "@/features/settings/model/use-settings-store";
import type { AccessMode, RoomDetail } from "../../api/contracts";
import { useDeleteRoomMutation, useUpdateRoomMutation } from "../../api/queries";
import { ACCESS_OPTIONS } from "../../model/create-room-form";
import { validateUpdateRoom } from "../../model/edit-room-form";
import { mapRoomError } from "../../model/errors";
import { ThemeCard } from "@/shared/components/desktop/theme-card";

type Props = {
    room: RoomDetail;
    onBack: () => void;
    onSaved: () => void;
    onDeleted: () => void;
};

export function DesktopRoomEdit({ room, onBack, onSaved, onDeleted }: Props) {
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
            <form
                onSubmit={handleSubmit}
                className="flex flex-col gap-5 rounded-2xl border border-line bg-panel/60 p-6"
            >
                <div className="flex items-center gap-3">
                    <button
                        type="button"
                        onClick={onBack}
                        disabled={isBusy}
                        className="inline-flex size-8 cursor-pointer items-center justify-center rounded-lg border border-line bg-bg text-faint transition-colors hover:border-ink/40 hover:text-ink disabled:opacity-50"
                        aria-label="Назад к проекту"
                    >
                        <ArrowLeft className="size-4" />
                    </button>
                    <div>
                        <h1 className="text-[18px] font-bold text-ink">Настройки комнаты</h1>
                        <p className={appTextDesktop.meta}>
                            Измените название, оформление, пароль или доступ
                        </p>
                    </div>
                </div>

                <Input
                    label="Название проекта"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    disabled={isBusy}
                />

                <div className="flex flex-col gap-2">
                    <span className="text-[12px] font-medium text-faint">
                        Оформление комнаты
                    </span>
                    <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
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
                    <div className="grid grid-cols-3 gap-2.5">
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
                    />
                )}

                {localError && <ErrorNote text={localError} />}
                {serverError && <ErrorNote text={mapRoomError(serverError)} />}

                <div className="flex items-center justify-end gap-2.5 pt-2">
                    <Button
                        type="button"
                        variant="ghost"
                        onClick={onBack}
                        disabled={isBusy}
                        className="border border-line bg-bg/60"
                    >
                        Отмена
                    </Button>
                    <Button type="submit" variant="accent" disabled={isBusy}>
                        {updateMutation.isPending ? "Сохраняем..." : "Сохранить"}
                    </Button>
                </div>
            </form>

            {/* Опасная зона */}
            <div className="flex items-center justify-between gap-4 rounded-2xl border border-status-rejected-ink/25 bg-status-rejected-bg/40 p-5">
                <div>
                    <p className="text-[13px] font-bold text-ink">Удаление проекта</p>
                    <p className="mt-0.5 text-[12px] text-faint">
                        Комната, все версии и комментарии будут удалены навсегда.
                    </p>
                </div>

                {!confirmDelete ? (
                    <button
                        type="button"
                        disabled={isBusy}
                        onClick={() => setConfirmDelete(true)}
                        className="inline-flex h-9 shrink-0 cursor-pointer items-center gap-1.5 rounded-[10px] border border-status-rejected-ink/30 bg-bg px-3.5 text-[12px] font-semibold text-status-rejected-ink transition-colors hover:bg-status-rejected-bg"
                    >
                        <Trash2 className="size-3.5" />
                        <span>Удалить</span>
                    </button>
                ) : (
                    <div className="flex shrink-0 items-center gap-2">
                        <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => void handleDelete()}
                            className="inline-flex h-9 cursor-pointer items-center rounded-[10px] bg-status-rejected-ink px-3.5 text-[12px] font-semibold text-white disabled:opacity-50"
                        >
                            {deleteMutation.isPending ? "Удаляем..." : "Да, удалить"}
                        </button>
                        <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => setConfirmDelete(false)}
                            className="inline-flex h-9 cursor-pointer items-center rounded-[10px] bg-bg px-3 text-[12px] font-medium text-ink"
                        >
                            Отмена
                        </button>
                    </div>
                )}
            </div>
        </div>
    );
}
