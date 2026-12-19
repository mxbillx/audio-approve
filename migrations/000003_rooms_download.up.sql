-- Скачивание оригинала версии: по умолчанию закрыто, владелец открывает
-- вручную (PATCH /api/v1/rooms/{room_id}/versions/{version_id}).
ALTER TABLE rooms.audio_versions
    ADD COLUMN allow_download BOOLEAN NOT NULL DEFAULT FALSE;
