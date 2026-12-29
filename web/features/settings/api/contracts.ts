export type PlanTier = "free" | "pro";

export type SubscriptionMeResponse = {
    plan_tier: PlanTier;
    max_rooms: number;
    rooms_used: number;
    max_versions: number;
    max_storage_bytes: number;
    storage_used_bytes: number;
    max_file_size_bytes: number;
    max_audio_duration_ms: number;
    uploads_used: number;
    max_uploads: number | null; // null на Pro (безлимит загрузок)
};