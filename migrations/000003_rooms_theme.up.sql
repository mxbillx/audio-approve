-- Оформление комнаты: палитра, в которой комната открывается по ссылке.
-- Список значений тот же, что room.Theme в services/rooms.
ALTER TABLE rooms.rooms
    ADD COLUMN theme TEXT NOT NULL DEFAULT 'light'
        CHECK (theme IN ('light', 'warm', 'silver', 'olive', 'dark', 'midnight', 'noir', 'crimson'));
