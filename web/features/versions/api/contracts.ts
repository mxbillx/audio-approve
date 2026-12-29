// Контракт core-api/versions — один в один с Go-структурами (VersionHandler).
// Бэкенд использует DisallowUnknownFields, поэтому в Request-типах строго только разрешённые поля.

export type { Version, ProcessingStatus, AccessStatus } from "@/features/rooms/api/contracts";

// POST /rooms/{room_id}/versions/upload-url
export type UploadVersionUrlRequest = {
    file_name: string;
    file_size_bytes: number;
    display_name?: string;
};

export type UploadVersionUrlResponse = {
    audio_id: string;
    upload_url: string;
    transcode_token: string;
    expires_in: number;
};

// PATCH /rooms/{room_id}/versions/{version_id}
export type UpdateVersionRequest = {
    display_name?: string;
    version_number?: number;
    allow_download?: boolean;
};

// GET /versions/{version_id}/download
export type VersionDownloadLinkResponse = {
    url: string;
    expires_in: number;
};
