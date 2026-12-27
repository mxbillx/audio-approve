export const routes = {
    home: () => "/",
    roomShare: (slug: string) => `/s/${encodeURIComponent(slug)}`,
} as const;

export function buildAbsoluteUrl(path: string): string {
    if (typeof window === "undefined") return path;
    return new URL(path, window.location.origin).toString();
}