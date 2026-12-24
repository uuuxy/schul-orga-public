-- +goose Up
-- Die Schulleitung ändert die Stunden der Klassen selbst. Eine Tafel gilt ab ihrem Schuljahr, bis es für
-- den Jahrgang im Zweig eine neuere gibt: Wer das nächste Jahr plant, ändert damit nicht das laufende.
-- Leer steht für die Vorgabe, mit der die Datenbank beginnt.
ALTER TABLE curriculum_hours ADD COLUMN ab_schuljahr TEXT NOT NULL DEFAULT '';
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_grade_branch_subject_id_key;
ALTER TABLE curriculum_hours ADD CONSTRAINT curriculum_hours_eindeutig UNIQUE (branch, grade, ab_schuljahr, subject_id);

-- +goose Down
DELETE FROM curriculum_hours WHERE ab_schuljahr <> '';
ALTER TABLE curriculum_hours DROP CONSTRAINT curriculum_hours_eindeutig;
ALTER TABLE curriculum_hours DROP COLUMN ab_schuljahr;
ALTER TABLE curriculum_hours ADD CONSTRAINT curriculum_hours_grade_branch_subject_id_key UNIQUE (grade, branch, subject_id);
