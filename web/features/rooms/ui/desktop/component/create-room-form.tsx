"use client";

import { useState, type SubmitEvent } from "react";
import { ArrowLeft } from "lucide-react";
import { Button } from "@/shared/components/desktop/button";
import { ErrorNote } from "@/shared/components/desktop/error-note";
import { Input } from "@/shared/components/desktop/input";
import { OptionCard } from "@/shared/components/desktop/option-card";
import { appTextDesktop } from "@/shared/styles/typography";
import type { AccessMode, CreateRoomRequest } from "../../../api/contracts";
import { ACCESS_OPTIONS, validateCreateRoom } from "../../../model/create-room-form";
import { PasswordInput } from "@/shared/components/desktop/password-input";

type Props = {
    isSubmitting: boolean;
    onBack: () => void;
    onSubmit: (payload: CreateRoomRequest) => Promise<void>;
};

export function CreateRoomForm({ isSubmitting, onBack, onSubmit }: Props) {
    const [title, setTitle] = useState("");
    const [accessMode, setAccessMode] = useState<AccessMode>("public");
    const [password, setPassword] = useState("");
    const [localError, setLocalError] = useState<string | null>(null);
    const handleBack = () => {
        setTitle("");
        setAccessMode("public");
        setPassword("");
        setLocalError(null);
        onBack();
    };

    const handleSubmit = async (e: SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        setLocalError(null);

        const result = validateCreateRoom(title, accessMode, password);
        if ("error" in result) {
            setLocalError(result.error);
            return;
        }
        await onSubmit(result.payload);
    };

    return (
        <form onSubmit={handleSubmit} className="flex flex-col gap-5 rounded-2xl border border-line bg-panel/60 p-6">
            <div className="flex items-center gap-3">
                <button
                    type="button"
                    onClick={handleBack}
                    disabled={isSubmitting}
                    className="inline-flex size-8 cursor-pointer items-center justify-center rounded-lg border border-line bg-bg text-faint transition-colors hover:border-ink/40 hover:text-ink disabled:opacity-50"
                    aria-label="Назад к списку"
                >
                    <ArrowLeft className="size-4" />
                </button>
                <div>
                    <h1 className="text-[18px] font-bold text-ink">Новая комната</h1>
                    <p className={appTextDesktop.meta}>Настройте название и уровень доступа</p>
                </div>
            </div>

            <Input
                label="Название"
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Название трека или релиза"
                autoFocus
                disabled={isSubmitting}
            />

            <div className="flex flex-col gap-2">
                <span className="text-[12px] font-medium text-faint">Доступ</span>
                <div className="grid grid-cols-3 gap-2.5">
                    {ACCESS_OPTIONS.map((opt) => (
                        <OptionCard
                            key={opt.value}
                            title={opt.title}
                            hint={opt.hint}
                            active={accessMode === opt.value}
                            disabled={isSubmitting}
                            onClick={() => setAccessMode(opt.value)}
                        />
                    ))}
                </div>
            </div>

            {accessMode === "password" && (
                <PasswordInput
                    label="Пароль для входа в комнату"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    placeholder="Минимум 4 символа"
                    disabled={isSubmitting}
                />
            )}

            {localError && <ErrorNote text={localError} />}

            <div className="flex items-center justify-end gap-2.5 pt-2">
                <Button
                    type="button"
                    variant="ghost"
                    onClick={onBack}
                    disabled={isSubmitting}
                    className="border border-line bg-bg/60"
                >
                    Отмена
                </Button>
                <Button type="submit" variant="accent" disabled={isSubmitting}>
                    {isSubmitting ? "Создаём..." : "Создать"}
                </Button>
            </div>

        </form>
    );
}

