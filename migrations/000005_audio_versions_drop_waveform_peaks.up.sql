-- Пики волны (2000 значений из события audio.ready) заменены файлами трёх
-- уровней детализации: transcoder кладёт их в S3 рядом с нарезкой
-- (<audio-stream>/<id>/l0.bin, l1.bin, l2.bin). Колонку больше никто не пишет.
ALTER TABLE rooms.audio_versions
    DROP COLUMN waveform_peaks;
