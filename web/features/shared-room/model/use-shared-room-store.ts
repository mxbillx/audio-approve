import { create } from "zustand";
import { ApiError } from "@/shared/api/api-error";
import type { ViewRoomResponse } from "../api/contracts";
import { mapSharedRoomLoadError } from "./errors";

export type SharedRoomState =
    | { status: "loading" }
    | { status: "password_required"; error?: string }
    | { status: "frozen" }
    | { status: "not_found" }
    | { status: "ready"; room: ViewRoomResponse }
    | { status: "error"; message: string };

const GUEST_TOKEN_PREFIX = "guest_token:";

export function readGuestToken(slug: string): string | null {
    if (typeof window === "undefined" || !slug) return null;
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

function writeGuestToken(slug: string, token: string, expiresInSec: number) {
    if (typeof window === "undefined") return;
    const expiresAt = Date.now() + Math.max(0, expiresInSec - 10) * 1000;
    sessionStorage.setItem(`${GUEST_TOKEN_PREFIX}${slug}`, JSON.stringify({ token, expiresAt }));
}

function removeGuestToken(slug: string) {
    if (typeof window === "undefined") return;
    sessionStorage.removeItem(`${GUEST_TOKEN_PREFIX}${slug}`);
}

interface SharedRoomStore {
    tokensBySlug: Record<string, string | null>;
    unlockErrorBySlug: Record<string, string | undefined>;
    activeVersionId: string | null;

    setGuestToken: (slug: string, token: string, expiresInSec: number) => void;
    clearGuestToken: (slug: string) => void;
    setUnlockError: (slug: string, error?: string) => void;
    setActiveVersionId: (versionId: string | null) => void;
}

export const useSharedRoomStore = create<SharedRoomStore>((set) => ({
    tokensBySlug: {},
    unlockErrorBySlug: {},
    activeVersionId: null,

    setGuestToken: (slug, token, expiresInSec) => {
        writeGuestToken(slug, token, expiresInSec);
        set((state) => ({
            tokensBySlug: { ...state.tokensBySlug, [slug]: token },
            unlockErrorBySlug: { ...state.unlockErrorBySlug, [slug]: undefined },
        }));
    },

    clearGuestToken: (slug) => {
        removeGuestToken(slug);
        set((state) => ({
            tokensBySlug: { ...state.tokensBySlug, [slug]: null },
        }));
    },

    setUnlockError: (slug, error) =>
        set((state) => ({
            unlockErrorBySlug: { ...state.unlockErrorBySlug, [slug]: error },
        })),

    setActiveVersionId: (versionId) => set({ activeVersionId: versionId }),
}));

export function resolveSharedRoomState(params: {
    data?: ViewRoomResponse;
    error: unknown;
    isLoading: boolean;
    unlockError?: string;
}): SharedRoomState {
    const { data, error, isLoading, unlockError } = params;

    if (data) {
        return { status: "ready", room: data };
    }

    if (error instanceof ApiError) {
        if (error.status === 402 || error.code === "room_frozen") {
            return { status: "frozen" };
        }

        if (
            error.status === 401 ||
            error.code === "password_required" ||
            error.code === "invalid_guest_token"
        ) {
            return { status: "password_required", error: unlockError };
        }

        if (
            error.status === 404 ||
            error.code === "room_not_found" ||
            error.code === "forbidden"
        ) {
            return { status: "not_found" };
        }
    }

    if (isLoading) {
        return { status: "loading" };
    }

    return { status: "error", message: mapSharedRoomLoadError(error) };
}

