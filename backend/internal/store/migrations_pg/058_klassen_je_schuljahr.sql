-- +goose Up
-- +goose StatementBegin
-- Planungsseite mit Jahresablauf (docs/OFFEN.md, Schritt 5).
--
-- 1. Klassen gehören zu einem Schuljahr. Bisher gab es sie einmal für alle Jahre: Wer für das
--    nächste Jahr eine 5g weniger plante, änderte damit auch das laufende. Jede Klasse bekommt je
--    Schuljahr, in dem es Planungsdaten gibt, und für das laufende eine eigene Zeile; Wünsche und
--    Zuteilungen ziehen auf die Zeile ihres Jahres um.
CREATE TEMP TABLE planungsjahre ON COMMIT DROP AS
SELECT school_year AS jahr FROM wishes
UNION
SELECT school_year FROM zuteilungen
UNION
SELECT school_year FROM planning_settings WHERE submission_deadline IS NOT NULL
UNION
SELECT to_char(beginn, 'YY') || '/' || to_char(beginn + INTERVAL '1 year', 'YY')
FROM (SELECT CURRENT_DATE - CASE WHEN EXTRACT(MONTH FROM CURRENT_DATE) < 8 THEN INTERVAL '1 year' ELSE INTERVAL '0' END AS beginn) heute;

ALTER TABLE classes DROP CONSTRAINT IF EXISTS classes_name_key;
ALTER TABLE classes ADD COLUMN school_year VARCHAR(10);
ALTER TABLE classes ADD COLUMN alte_id INTEGER;

INSERT INTO classes (name, grade_level, school_type, school_year, alte_id)
SELECT c.name, c.grade_level, c.school_type, j.jahr, c.id
FROM classes c CROSS JOIN planungsjahre j
ORDER BY j.jahr, c.id;

UPDATE wishes w SET class_id = c.id
FROM classes c WHERE c.alte_id = w.class_id AND c.school_year = w.school_year;
UPDATE zuteilungen z SET class_id = c.id
FROM classes c WHERE c.alte_id = z.class_id AND c.school_year = z.school_year;

DELETE FROM classes WHERE school_year IS NULL;
ALTER TABLE classes DROP COLUMN alte_id;
ALTER TABLE classes ALTER COLUMN school_year SET NOT NULL;
ALTER TABLE classes ADD CONSTRAINT classes_jahr_name_key UNIQUE (school_year, name);

-- Ein Wunsch und eine Zuteilung gehören immer zu einer Klasse desselben Schuljahres.
ALTER TABLE classes ADD CONSTRAINT classes_id_jahr_key UNIQUE (id, school_year);
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_class_id_fkey;
ALTER TABLE wishes ADD CONSTRAINT wishes_klasse_jahr_fkey
    FOREIGN KEY (class_id, school_year) REFERENCES classes (id, school_year) ON DELETE CASCADE;
ALTER TABLE zuteilungen DROP CONSTRAINT IF EXISTS zuteilungen_class_id_fkey;
ALTER TABLE zuteilungen ADD CONSTRAINT zuteilungen_klasse_jahr_fkey
    FOREIGN KEY (class_id, school_year) REFERENCES classes (id, school_year) ON DELETE CASCADE;

-- 2. Wie viele Klassen es gibt, stand zusätzlich im „Bedarf“ und wich ab, sobald man die Zahl
--    senkte (die Klassen blieben). Die Klassen selbst sind jetzt die Angabe; den Bedarf je Fach
--    (Typ FACH) las niemand.
DROP TABLE bedarf;

-- 3. Veröffentlicht am …: is_published wurde überall gelesen, aber nirgends gesetzt.
ALTER TABLE school_years ADD COLUMN published_at TIMESTAMPTZ;
UPDATE school_years SET published_at = NOW() WHERE is_published;
ALTER TABLE school_years DROP COLUMN is_published;

-- 4. Unbenutzt seit November 2026 (docs/OFFEN.md, Befunde).
DROP TABLE IF EXISTS idempotency_keys;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE TABLE idempotency_keys (
    key_hash VARCHAR(64) PRIMARY KEY,
    status_code INT NOT NULL,
    response_body BYTEA,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_idempotency_keys_expires ON idempotency_keys (expires_at);

ALTER TABLE school_years ADD COLUMN is_published BOOLEAN DEFAULT false;
UPDATE school_years SET is_published = published_at IS NOT NULL;
ALTER TABLE school_years DROP COLUMN published_at;

CREATE TABLE bedarf (
    id TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    prefix TEXT NOT NULL,
    type TEXT NOT NULL,
    soll INTEGER NOT NULL DEFAULT 0
);

-- Zurück auf eine Zeile je Name: die mit der kleinsten ID trägt danach alle Jahre.
ALTER TABLE wishes DROP CONSTRAINT wishes_klasse_jahr_fkey;
ALTER TABLE zuteilungen DROP CONSTRAINT zuteilungen_klasse_jahr_fkey;
UPDATE wishes w SET class_id = erste.id
FROM classes c JOIN (SELECT name, MIN(id) AS id FROM classes GROUP BY name) erste ON erste.name = c.name
WHERE c.id = w.class_id;
UPDATE zuteilungen z SET class_id = erste.id
FROM classes c JOIN (SELECT name, MIN(id) AS id FROM classes GROUP BY name) erste ON erste.name = c.name
WHERE c.id = z.class_id;
DELETE FROM classes WHERE id NOT IN (SELECT MIN(id) FROM classes GROUP BY name);
ALTER TABLE classes DROP CONSTRAINT classes_id_jahr_key;
ALTER TABLE classes DROP CONSTRAINT classes_jahr_name_key;
ALTER TABLE classes DROP COLUMN school_year;
ALTER TABLE classes ADD CONSTRAINT classes_name_key UNIQUE (name);
ALTER TABLE wishes ADD CONSTRAINT wishes_class_id_fkey
    FOREIGN KEY (class_id) REFERENCES classes (id) ON DELETE CASCADE;
ALTER TABLE zuteilungen ADD CONSTRAINT zuteilungen_class_id_fkey
    FOREIGN KEY (class_id) REFERENCES classes (id) ON DELETE CASCADE;
-- +goose StatementEnd
