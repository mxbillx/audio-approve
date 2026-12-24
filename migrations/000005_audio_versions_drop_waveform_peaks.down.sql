-- Прежние пики не вернуть: события audio.ready уже выходят без них.
ALTER TABLE rooms.audio_versions
    ADD COLUMN waveform_peaks REAL[] NULL;
