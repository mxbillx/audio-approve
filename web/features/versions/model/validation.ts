// src/features/versions/model/validation.ts

export const ALLOWED_AUDIO_EXTENSIONS = [
    ".wav",
    ".flac",
    ".mp3",
    ".ogg",
    ".m4a",
    ".aac",
    ".aiff",
    ".aif",
    ".aifc",
] as const;

export const AUDIO_FILE_ACCEPT = ALLOWED_AUDIO_EXTENSIONS.join(",");

export function isAllowedAudioFile(fileName: string): boolean {
    const lower = fileName.toLowerCase();
    return ALLOWED_AUDIO_EXTENSIONS.some((ext) => lower.endsWith(ext));
}

export function stripFileExtension(fileName: string): string {
    const lastDot = fileName.lastIndexOf(".");
    return lastDot > 0 ? fileName.slice(0, lastDot) : fileName;
}
