"use client";

import { useState, type SubmitEvent } from "react";
import { Button } from "@/shared/components/desktop/button";
import { ErrorNote } from "@/shared/components/desktop/error-note";
import { Input } from "@/shared/components/desktop/input";

type Props = {
    email: string;
    pending: boolean;
    serverError: string | null;
    onChange: (email: string) => void;
    onSubmit: () => void;
};

function validate(value: string): string | null {
    if (!value.trim()) return "Введите почту — на неё придёт код входа.";
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value.trim())) {
        return "Похоже, в адресе опечатка. Проверьте почту.";
    }
    return null;
}

export function EmailStep({ email, pending, serverError, onChange, onSubmit }: Props) {
    const [validationError, setValidationError] = useState<string | null>(null);

    const handleChange = (value: string) => {
        setValidationError(null);
        onChange(value);
    };

    const handleSubmit = (e: SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        const problem = validate(email);
        if (problem) {
            setValidationError(problem);
            return;
        }
        onSubmit();
    };

    return (
        <form onSubmit={handleSubmit} noValidate className="flex flex-col gap-4">
            <Input
                type="email"
                name="email"
                label="Почта"
                placeholder="you@studio.ru"
                autoComplete="email"
                autoFocus
                value={email}
                onChange={(e) => handleChange(e.target.value)}
                disabled={pending}
                error={validationError ?? undefined}
            />
            {serverError && <ErrorNote text={serverError} />}
            <Button type="submit" size="md" disabled={pending} className="mt-1 w-full">
                {pending ? "Отправляем…" : "Получить код"}
            </Button>
        </form>
    );
}
