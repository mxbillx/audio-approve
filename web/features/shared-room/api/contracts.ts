import type { Room, Version } from "@/features/rooms/api/contracts";

// Если у тебя уже есть фича comments с типом Comment — импортируй его оттуда.
// Пока держим базовую структуру из comment.Response.
export type SharedComment = {
    id: string;
    author_name?: string;
    body: string;
    start_ms?: number;
    end_ms?: number | null;
    version_id?: string;
    created_at: string;
};

// GET /api/s/{share_slug}
export type ViewRoomResponse = Room & {
    versions: Version[];
    comments: SharedComment[];
};

// POST /api/s/{share_slug}/unlock
export type UnlockRoomRequest = {
    password: string;
};

export type UnlockRoomResponse = {
    guest_token: string;
    expires_in: number;
};
