"use client";

import { useState, type SubmitEvent } from "react";
import { ArrowLeft } from "lucide-react";
import { Button } from "@/shared/components/mobile/button";
import { ErrorNote } from "@/shared/components/mobile/error-note";
import { Input } from "@/shared/components/mobile/input";
import { OptionCard } from "@/shared/components/mobile/option-card";
import { PasswordInput } from "@/shared/components/mobile/password-input";
import { appTextMobile } from "@/shared/styles/typography";
import {
    APP_THEMES,
    useSettingsStore,
    type AppTheme,
} from "@/features/settings/model/use-settings-store";
import type { AccessMode, CreateRoomRequest } from "../../../api/contracts";
import { ACCESS_OPTIONS, validateCreateRoom } from "../../../model/create-room-form";
import { ThemeCard } from "@/shared/components/mobile/theme-card";

type Props = {
    isSubmitting: boolean;
    onBack: () => void;
    onSubmit: (payload: CreateRoomRequest) => Promise<void>;
};

export function CreateRoomForm({ isSubmitting, onBack, onSubmit }: Props) {
    const defaultTheme = useSettingsStore((s) => s.theme);

    const [title, setTitle] = useState("");
    const [accessMode, setAccessMode] = useState<AccessMode>("public");
    const [password, setPassword] = useState("");
    const [theme, setTheme] = useState<AppTheme>(defaultTheme);
    const [localError, setLocalError] = useState<string | null>(null);

    const handleBack = () => {
        setTitle("");
        setAccessMode("public");
        setPassword("");
        setTheme(defaultTheme);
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
        await onSubmit({ ...result.payload, theme });
    };

    return (
        <form onSubmit={handleSubmit} className="flex flex-col gap-5">
            <div>
                <button
                    type="button"
                    onClick={handleBack}
                    disabled={isSubmitting}
                    className={`-ml-2 inline-flex min-h-10 items-center gap-1.5 px-2 active:opacity-75 disabled:opacity-45 ${appTextMobile.navLink}`}
                >
                    <ArrowLeft className="size-4" />
                    <span>Проекты</span>
                </button>
                <p className={`${appTextMobile.eyebrow} mt-2`}>Новый проект</p>
                <h1 className="mt-1 font-sans text-[26px] font-bold leading-tight tracking-tight text-ink">
                    Новая комната
                </h1>
                <p className={`mt-1 ${appTextMobile.meta}`}>
                    Настройте название, оформление и уровень доступа
                </p>
            </div>

            <Input
                label="Название"
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                placeholder="Название трека или релиза"
                autoComplete="off"
                autoFocus
                disabled={isSubmitting}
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
                            disabled={isSubmitting}
                            onSelect={setTheme}
                        />
                    ))}
                </div>
            </div>

            <div className="flex flex-col gap-2">
                <span className="text-[12px] font-medium text-faint">Доступ</span>
                <div className="flex flex-col gap-2">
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
                    className="h-12 bg-panel/60 text-[15px]"
                />
            )}

            {localError && <ErrorNote text={localError} />}

            <div className="flex flex-col gap-2.5 pt-2">
                <Button
                    type="submit"
                    variant="accent"
                    size="md"
                    disabled={isSubmitting}
                    className="h-12 w-full"
                >
                    {isSubmitting ? "Создаём..." : "Создать комнату"}
                </Button>
                <Button
                    type="button"
                    variant="ghost"
                    size="md"
                    onClick={onBack}
                    disabled={isSubmitting}
                    className="h-11 w-full border border-line bg-panel/60 text-faint"
                >
                    Отмена
                </Button>
            </div>
        </form>
    );
}
