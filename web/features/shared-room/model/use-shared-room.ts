import { useCallback, useEffect, useState } from "react";
import { ApiError } from "@/shared/api/api-error";
import type { ViewRoomResponse } from "../api/contracts";
import { getSharedRoom, unlockSharedRoom } from "../api/requests";

export type SharedRoomState =
    | { status: "loading" }
    | { status: "password_required"; error?: string }
    | { status: "frozen" }
    | { status: "not_found" }
    | { status: "ready"; room: ViewRoomResponse }
    | { status: "error"; message: string };

const GUEST_TOKEN_PREFIX = "guest_token:";

function readGuestToken(slug: string): string | null {
    if (typeof window === "undefined") return null;
    try {
        const raw = sessionStorage.getItem(`${GUEST_TOKEN_PREFIX}${slug}`);
        if (!raw) return null;
        const parsed = JSON.parse(raw) as { token: string; expiresAt: number };
        if (Date.now() >= parsed.expiresAt) {
            sessionStorage.removeItem(`${GUEST_TOKEN_PREFIX}${slug}`);
            return null;
        }
        return parsed.token;
    } catch {
        return null;
    }
}

function saveGuestToken(slug: string, token: string, expiresInSec: number) {
    if (typeof window === "undefined") return;
    // Запас 10 секунд на сетевой лаг
    const expiresAt = Date.now() + Math.max(0, expiresInSec - 10) * 1000;
    sessionStorage.setItem(`${GUEST_TOKEN_PREFIX}${slug}`, JSON.stringify({ token, expiresAt }));
}

function clearGuestToken(slug: string) {
    if (typeof window === "undefined") return;
    sessionStorage.removeItem(`${GUEST_TOKEN_PREFIX}${slug}`);
}

export function useSharedRoom(slug: string) {
    const [state, setState] = useState<SharedRoomState>({ status: "loading" });
    const [isUnlocking, setIsUnlocking] = useState(false);

    const loadRoom = useCallback(
        async (explicitGuestToken?: string | null) => {
            setState({ status: "loading" });
            const guestToken = explicitGuestToken ?? readGuestToken(slug);

            try {
                const room = await getSharedRoom(slug, guestToken);
                setState({ status: "ready", room });
            } catch (err) {
                if (err instanceof ApiError) {
                    // 402 Payment Required + code "room_frozen" из h.view
                    if (err.status === 402 || err.code === "room_frozen") {
                        setState({ status: "frozen" });
                        return;
                    }

                    // Комната закрыта паролем или guest_token протух
                    if (err.code === "password_required" || err.code === "invalid_guest_token") {
                        clearGuestToken(slug);
                        setState({ status: "password_required" });
                        return;
                    }

                    // Приватная комната или неверный slug
                    if (err.status === 404 || err.code === "room_not_found" || err.code === "forbidden") {
                        setState({ status: "not_found" });
                        return;
                    }

                    if (err.status === 401) {
                        // Если был старый guest_token — чистим и просим пароль заново
                        if (guestToken) {
                            clearGuestToken(slug);
                            setState({ status: "password_required" });
                            return;
                        }
                        setState({ status: "password_required" });
                        return;
                    }
                }

                const message =
                    err instanceof Error && err.message ? err.message : "Не удалось загрузить комнату";
                setState({ status: "error", message });
            }
        },
        [slug]
    );

    useEffect(() => {
        void loadRoom();
    }, [loadRoom]);

    const submitPassword = useCallback(
        async (password: string) => {
            setIsUnlocking(true);
            try {
                const res = await unlockSharedRoom(slug, { password });
                saveGuestToken(slug, res.guest_token, res.expires_in);
                await loadRoom(res.guest_token);
            } catch (err) {
                let message = "Неверный пароль";
                if (err instanceof ApiError) {
                    if (err.code === "invalid_password") {
                        message = "Неверный пароль";
                    } else if (err.status === 429) {
                        message = err.retryAfter
                            ? `Слишком много попыток. Попробуйте через ${err.retryAfter} сек.`
                            : "Слишком много попыток. Попробуйте позже.";
                    } else if (err.code === "password_not_required") {
                        await loadRoom(null);
                        return;
                    }
                }
                setState({ status: "password_required", error: message });
            } finally {
                setIsUnlocking(false);
            }
        },
        [slug, loadRoom]
    );

    return {
        state,
        isUnlocking,
        submitPassword,
        retry: () => loadRoom(),
    };
}
