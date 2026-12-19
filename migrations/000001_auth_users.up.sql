-- Пользователи входа по одноразовому коду. Схема auth — своя у каждого
-- сервиса: все живут в одной БД (POSTGRES_DB) и не мешают друг другу таблицами.
CREATE SCHEMA IF NOT EXISTS auth;

CREATE TABLE auth.users (
    -- uuidv7() — нативная функция Postgres 18: time-упорядоченный id,
    -- в отличие от случайного v4 не фрагментирует индекс.
    id            UUID         PRIMARY KEY DEFAULT uuidv7(),
    email         VARCHAR(255) NOT NULL UNIQUE,         -- канонический: без пробелов по краям, в нижнем регистре
    role          VARCHAR(32)  NOT NULL DEFAULT 'user', -- 'user' | 'admin'
    is_blocked    BOOLEAN      NOT NULL DEFAULT FALSE,  -- мгновенный бан спамера
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    last_login_at TIMESTAMPTZ                             -- обновляется при каждом входе
);
