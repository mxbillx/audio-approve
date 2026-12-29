"use client";

import { useSyncExternalStore } from "react";

const DESKTOP_MEDIA_QUERY = "(min-width: 768px)";

function subscribe(callback: () => void) {
    const mql = window.matchMedia(DESKTOP_MEDIA_QUERY);
    mql.addEventListener("change", callback);
    return () => mql.removeEventListener("change", callback);
}

function getSnapshot(): boolean {
    return window.matchMedia(DESKTOP_MEDIA_QUERY).matches;
}

function getServerSnapshot(): boolean | null {
    return null;
}

// Возвращает null при SSR и первом кадре гидратации, затем true (desktop) или false (mobile)
export function useIsDesktop(): boolean | null {
    return useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);
}
