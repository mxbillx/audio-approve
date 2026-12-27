-- Комнаты с аудио, таймкод-комментарии и выжимка подписки пользователя.
-- Схема rooms — своя у сервиса (как auth): все живут в одной БД (POSTGRES_DB)
-- и не мешают друг другу таблицами.
--
-- Изменения тарифа (Free <-> Pro) применяются в одной транзакции: комнаты и
-- версии, не укладывающиеся в лимиты, замораживаются, но остаются на месте.
CREATE SCHEMA IF NOT EXISTS rooms;

-- 1. Выжимка подписки и лимитов пользователя (обновляется по событиям из NATS)
CREATE TABLE rooms.user_subscriptions (
    user_id               UUID PRIMARY KEY,
    plan_tier             VARCHAR(20) NOT NULL DEFAULT 'free'
                          CHECK (plan_tier IN ('free', 'pro')),
    max_rooms             INT NOT NULL DEFAULT 1,               -- 1 на Free, 50 на Pro
    max_versions          INT NOT NULL DEFAULT 2,               -- 2 (A/B) на Free, 12 на Pro
    max_storage_bytes     BIGINT NOT NULL DEFAULT 104857600,    -- 100 МБ на Free, 50 ГБ (53687091200) на Pro
    max_file_size_bytes   BIGINT NOT NULL DEFAULT 52428800,     -- 50 МБ на Free, 500 МБ (524288000) на Pro
    max_audio_duration_ms INT NOT NULL DEFAULT 300000,          -- 5 мин на Free, 30 мин (1800000) на Pro
    total_uploads_used    INT NOT NULL DEFAULT 0,               -- макс 6 на Free (не уменьшается при удалении)
    sub_updated_at        TIMESTAMPTZ NOT NULL DEFAULT '1970-01-01 00:00:00Z',
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Комнаты (стеки для A/B/C/D/E сравнения)
CREATE TABLE rooms.rooms (
    id            UUID PRIMARY KEY DEFAULT uuidv7(),
    owner_id      UUID NOT NULL,
    title         VARCHAR(255) NOT NULL,
    share_slug    VARCHAR(64) NOT NULL UNIQUE,
    plan_tier     VARCHAR(20) NOT NULL DEFAULT 'free'
                  CHECK (plan_tier IN ('free', 'pro')),
    access_mode   VARCHAR(20) NOT NULL DEFAULT 'public'
                  CHECK (access_mode IN ('public', 'password', 'private')),
    password_hash TEXT NULL,
    access_status VARCHAR(20) NOT NULL DEFAULT 'active'
                  CHECK (access_status IN ('active', 'frozen')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ NULL
);

CREATE INDEX idx_rooms_owner_id
    ON rooms.rooms (owner_id)
    WHERE deleted_at IS NULL;

-- Жесткая защита на уровне БД: на тарифе 'free' у юзера может быть только 1 активная комната
CREATE UNIQUE INDEX uq_rooms_free_single_active
    ON rooms.rooms (owner_id)
    WHERE plan_tier = 'free' AND deleted_at IS NULL AND access_status = 'active';

-- 3. Версии аудио внутри комнаты (A, B, C, D, E...)
CREATE TABLE rooms.audio_versions (
    id                  UUID PRIMARY KEY DEFAULT uuidv7(),
    room_id             UUID NOT NULL REFERENCES rooms.rooms(id) ON DELETE CASCADE,
    version_number      SMALLINT NOT NULL,   -- 1, 2, 3, 4, 5
    display_name        VARCHAR(255) NOT NULL,
    lufs REAL NULL,
    allow_download BOOLEAN NOT NULL DEFAULT FALSE
    s3_original_key     TEXT NOT NULL,
    s3_stream_key       TEXT NULL,
    duration_ms         INT NULL CHECK (duration_ms IS NULL OR (duration_ms > 0 AND duration_ms <= 7200000)),
    file_size_bytes     BIGINT NOT NULL CHECK (file_size_bytes >= 0),
    processing_status   VARCHAR(20) NOT NULL DEFAULT 'pending'
                        CHECK (processing_status IN ('pending', 'processing', 'ready', 'failed')),
    access_status       VARCHAR(20) NOT NULL DEFAULT 'active'
                        CHECK (access_status IN ('active', 'frozen')),
    delete_scheduled_at TIMESTAMPTZ NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ NULL
);

-- Защита от дублей слотов (A, B, C...) в одной живой комнате
CREATE UNIQUE INDEX uq_audio_versions_room_slot
    ON rooms.audio_versions (room_id, slot_label)
    WHERE deleted_at IS NULL;

-- Быстрая сортировка кнопок A/B/C/D/E в плеере
CREATE INDEX idx_audio_versions_room_pos
    ON rooms.audio_versions (room_id, position)
    WHERE deleted_at IS NULL;

-- Индекс для крона, который удаляет просроченные замороженные файлы из S3
CREATE INDEX idx_audio_versions_delete_scheduled
    ON rooms.audio_versions (delete_scheduled_at)
    WHERE delete_scheduled_at IS NOT NULL AND deleted_at IS NULL;

-- 4. Таймкод-комментарии на волне
CREATE TABLE rooms.audio_comments (
    id           UUID PRIMARY KEY DEFAULT uuidv7(),
    room_id      UUID NOT NULL REFERENCES rooms.rooms(id) ON DELETE CASCADE,
    version_id   UUID NOT NULL REFERENCES rooms.audio_versions(id) ON DELETE CASCADE,
    parent_id    UUID NULL REFERENCES rooms.audio_comments(id) ON DELETE CASCADE,
    author_id    UUID NULL,
    guest_name   VARCHAR(100) NULL,
    timestamp_ms INT NOT NULL CHECK (timestamp_ms >= 0),
    body         TEXT NOT NULL CHECK (length(trim(body)) > 0),
    is_resolved  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audio_comments_version_ts
    ON rooms.audio_comments (version_id, timestamp_ms, created_at);
