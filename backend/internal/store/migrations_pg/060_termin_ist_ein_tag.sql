-- +goose Up
-- Der Termin eines Antrags ist ein Tag, keine Uhrzeit: Das Formular schrieb ihn als Mitternacht in
-- Weltzeit, und je nach Zeitzone wurde daraus 1 Uhr nachts oder der Tag davor.
ALTER TABLE tasks ALTER COLUMN due_date TYPE date USING (due_date AT TIME ZONE 'UTC')::date;

-- +goose Down
ALTER TABLE tasks ALTER COLUMN due_date TYPE timestamptz USING due_date::timestamp AT TIME ZONE 'UTC';
