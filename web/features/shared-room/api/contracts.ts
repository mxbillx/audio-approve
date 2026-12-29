import type { Room, Version } from "@/features/rooms/api/contracts";

export type CommentStatus = "open" | "in_progress" | "resolved" | "on_hold" | "rejected";

// Один в один с comment.Response на бэкенде
export type Comment = {
    id: string;
    version_id: string | null;
    parent_id: string | null;
    author_id: string | null;
    guest_name: string | null;
    timestamp_ms: number;
    body: string;
    status: CommentStatus;
    created_at: string;
};

// GET /api/s/{share_slug}
export type ViewRoomResponse = Room & {
    versions: Version[];
    comments: Comment[];
};

// POST /api/s/{share_slug}/unlock
export type UnlockRoomRequest = {
    password: string;
};

export type UnlockRoomResponse = {
    guest_token: string;
    expires_in: number;
};

// POST /api/s/{share_slug}/comments
export type CreateCommentRequest = {
    version_id: string;
    parent_id?: string | null;
    timestamp_ms: number;
    body: string;
    guest_name?: string;
};

// PATCH /api/rooms/{room_id}/comments/{comment_id}/status
export type SetCommentStatusRequest = {
    status: CommentStatus;
};
