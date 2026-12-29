"use client";

import { create } from "zustand";

export const APP_THEMES = [
    "light",
    "warm",
    "silver",
    "olive",
    "dark",
    "midnight",
    "noir",
    "crimson",
] as const;

export type AppTheme = (typeof APP_THEMES)[number];

export const THEME_BG_COLORS: Record<AppTheme, string> = {
    light: "#FFFFFF",
    warm: "#FAF7F2",
    silver: "#C2C8D1",
    olive: "#EEF1EC",
    dark: "#0D0F12",
    midnight: "#0B1120",
    noir: "#12100E",
    crimson: "#110F12",
};

const THEME_STORAGE_KEY = "aa-theme";

function isAppTheme(value: string | null): value is AppTheme {
    return value !== null && (APP_THEMES as readonly string[]).includes(value);
}

function syncThemeToDom(theme: AppTheme) {
    if (typeof document === "undefined") return;

    if (theme === "light") {
        document.documentElement.removeAttribute("data-theme");
    } else {
        document.documentElement.setAttribute("data-theme", theme);
    }

    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) {
        meta.setAttribute("content", THEME_BG_COLORS[theme]);
    }
}

function applyTheme(theme: AppTheme) {
    syncThemeToDom(theme);
    try {
        localStorage.setItem(THEME_STORAGE_KEY, theme);
    } catch {
        // Игнорируем в приватном режиме браузера
    }
}

function getInitialTheme(): AppTheme {
    if (typeof document === "undefined") return "light";
    const attr = document.documentElement.getAttribute("data-theme");
    return isAppTheme(attr) ? attr : "light";
}

interface SettingsStore {
    theme: AppTheme;
    confirmLogout: boolean;

    setTheme: (theme: AppTheme) => void;
    toggleTheme: () => void;
    setConfirmLogout: (open: boolean) => void;
    reset: () => void;
}

export const useSettingsStore = create<SettingsStore>((set, get) => ({
    theme: getInitialTheme(),
    confirmLogout: false,

    setTheme: (theme) => {
        applyTheme(theme);
        set({ theme });
    },

    toggleTheme: () => {
        const current = get().theme;
        const nextIndex = (APP_THEMES.indexOf(current) + 1) % APP_THEMES.length;
        const next = APP_THEMES[nextIndex];
        applyTheme(next);
        set({ theme: next });
    },

    setConfirmLogout: (open) => set({ confirmLogout: open }),

    reset: () => set({ confirmLogout: false }),
}));

function syncFromStorage() {
    try {
        const stored = localStorage.getItem(THEME_STORAGE_KEY);
        const nextTheme: AppTheme = isAppTheme(stored) ? stored : "light";
        if (useSettingsStore.getState().theme !== nextTheme) {
            syncThemeToDom(nextTheme);
            useSettingsStore.setState({ theme: nextTheme });
        }
    } catch {
        // Игнорируем в приватном режиме браузера
    }
}

if (typeof window !== "undefined") {
    window.addEventListener("storage", (e) => {
        if (e.key === THEME_STORAGE_KEY) {
            syncFromStorage();
        }
    });

    window.addEventListener("focus", syncFromStorage);
    document.addEventListener("visibilitychange", () => {
        if (document.visibilityState === "visible") {
            syncFromStorage();
        }
    });
}
