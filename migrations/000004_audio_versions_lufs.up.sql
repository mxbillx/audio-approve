-- Громкость версии по ITU-R BS.1770 (интегрированная LUFS): считает transcoder,
-- rooms сохраняет из события audio.ready. Нужна фронту — выравнивать громкость
-- при переключении треков (A/B). NULL — нарезки ещё нет или она не удалась.
ALTER TABLE rooms.audio_versions
    ADD COLUMN lufs REAL NULL;
