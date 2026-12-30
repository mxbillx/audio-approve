// Контракт core-api/rooms — один в один с Go-структурами (handler.go, response.go).
// Бэкенд использует DisallowUnknownFields, поэтому в Request-типах строго только разрешённые поля.

import type { AppTheme } from "@/features/settings/model/use-settings-store";

export type AccessMode = "public" | "password" | "private";
export type AccessStatus = "active" | "frozen";
export type PlanTier = "free" | "pro";
export type ProcessingStatus = "pending" | "processing" | "ready" | "failed";

export type Room = {
    id: string;
    title: string;
    share_slug: string;
    plan_tier: PlanTier;
    access_mode: AccessMode;
    access_status: AccessStatus;
    created_at: string;
    updated_at: string;
    theme: AppTheme;
};

export type Version = {
    id: string;
    version_number: number; // 1, 2, 3...
    display_name: string;
    duration_ms: number | null;
    lufs: number | null;
    file_size_bytes: number;
    processing_status: ProcessingStatus;
    access_status: AccessStatus;
    allow_download: boolean;
    created_at: string;
};

// GET /rooms/{room_id}
export type RoomDetail = Room & {
    versions: Version[];
};

// POST /rooms
export type CreateRoomRequest = {
    title: string;
    access_mode?: AccessMode;
    password?: string;
    theme?: AppTheme;
};

// PATCH /rooms/{room_id}
export type UpdateRoomRequest = {
    title?: string;
    access_mode?: AccessMode;
    password?: string;
    theme?: AppTheme;
};
