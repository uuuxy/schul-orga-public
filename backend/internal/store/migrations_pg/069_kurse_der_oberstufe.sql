-- +goose Up
-- Die Oberstufe plant Kurse statt Klassen. Jede Zeile ist ein Kurs: ein Fach in einer Spalte der Matrix
-- (classes, etwa 12GK3) mit seinen Wochenstunden. Für Klassen gilt weiter die Stundentafel.
CREATE TABLE kurse (
    class_id   INTEGER NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    subject_id TEXT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    stunden    INTEGER NOT NULL CHECK (stunden > 0),
    PRIMARY KEY (class_id, subject_id)
);
UPDATE subjects SET name = 'Tutorium' WHERE id = 'TUT';

-- +goose Down
UPDATE subjects SET name = 'Tutorium / Tutor' WHERE id = 'TUT';
DROP TABLE kurse;
DELETE FROM classes WHERE school_type = 'Oberstufe';
