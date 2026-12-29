export const routes = {
    home: () => "/",
    login: () => "/login",
    rooms: () => "/rooms",
    roomCreate: () => "/rooms/new",
    roomDetail: (roomId: string) => `/rooms/${encodeURIComponent(roomId)}`,
    roomEdit: (roomId: string) => `/rooms/${encodeURIComponent(roomId)}/edit`,
    roomShare: (slug: string) => `/rooms/s/${encodeURIComponent(slug)}`,
    settings: () => '/settings'
} as const;

export function buildAbsoluteUrl(path: string): string {
    if (typeof window === "undefined") return path;
    return new URL(path, window.location.origin).toString();
}