-- +goose Up
-- Das Kollegium steht an einer Stelle: users, eine Zeile je Lehrkraft, Adresse und Kürzel unter den
-- aktiven einmalig. Vorher legte jede Anmeldung eine Zeile mit erfundenem Kürzel an (die ersten
-- drei Buchstaben der Adresse), und dieselbe Zuordnung stand ein zweites Mal in teacher_codes. Was
-- eine Lehrkraft zu einem Schuljahr angibt (vorher „wunschzettel“), hängt an ihrer Zeile statt an
-- einer kopierten Adresse.

DROP TABLE teacher_codes;
-- Beides schreibt und liest niemand mehr.
DROP TABLE teacher_profiles;
DROP TABLE wishes_audit_log;
ALTER TABLE wishes DROP COLUMN note, DROP COLUMN is_qualified, DROP COLUMN version;

-- Entfernt ist, wer deleted_at trägt; ohne Adresse steht da, wer nur aus dem Import der Fächer
-- bekannt ist. Vorher sagten es die Adressen „deleted_…“ und „…@import.local“.
ALTER TABLE users DROP CONSTRAINT users_email_key;
ALTER TABLE users ALTER COLUMN email DROP NOT NULL;
UPDATE users SET deleted_at = COALESCE(deleted_at, NOW()), email = SUBSTRING(email FROM 9) WHERE email LIKE 'deleted\_%';
UPDATE users SET email = NULLIF(LOWER(TRIM(email)), ''), kuerzel = UPPER(TRIM(COALESCE(kuerzel, '')));
UPDATE users SET email = NULL WHERE email LIKE '%@import.local';
-- Tragen mehrere dasselbe Kürzel, bleibt die Lehrkraft mit Adresse, sonst die ältere Zeile. Die
-- andere kommt samt ihren Daten zurück, sobald die Schulleitung ihr ein eigenes einträgt.
UPDATE users SET deleted_at = NOW() WHERE deleted_at IS NULL AND id IN (
    SELECT id FROM (
        SELECT id, kuerzel, email,
               ROW_NUMBER() OVER (PARTITION BY kuerzel ORDER BY email IS NULL, id) AS je_kuerzel,
               ROW_NUMBER() OVER (PARTITION BY email ORDER BY id) AS je_adresse
        FROM users WHERE deleted_at IS NULL) AS aktive
    WHERE kuerzel = '' OR je_kuerzel > 1 OR (email IS NOT NULL AND je_adresse > 1));
ALTER TABLE users ALTER COLUMN kuerzel SET NOT NULL;
CREATE UNIQUE INDEX users_adresse_einmalig ON users (email) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX users_kuerzel_einmalig ON users (kuerzel) WHERE deleted_at IS NULL;

ALTER TABLE wunschzettel RENAME TO einsatzwuensche;
ALTER TABLE einsatzwuensche ADD COLUMN user_id INTEGER REFERENCES users(id) ON DELETE CASCADE;
UPDATE einsatzwuensche e SET user_id = (
    SELECT id FROM users u WHERE u.email = LOWER(TRIM(e.email)) ORDER BY deleted_at DESC NULLS FIRST, id LIMIT 1);
DELETE FROM einsatzwuensche a WHERE a.user_id IS NULL OR EXISTS (
    SELECT 1 FROM einsatzwuensche b WHERE b.user_id = a.user_id AND b.school_year = a.school_year AND b.id > a.id);
ALTER TABLE einsatzwuensche RENAME COLUMN stunden_reduziert TO grund;
ALTER TABLE einsatzwuensche RENAME COLUMN wuensche_aufsichten TO aufsichten;
ALTER TABLE einsatzwuensche RENAME COLUMN wuensche_allgemein TO stundenplan;
ALTER TABLE einsatzwuensche RENAME COLUMN sonstige_anmerkungen TO hinweis;
ALTER TABLE einsatzwuensche
    DROP COLUMN id, DROP COLUMN email, DROP COLUMN kuerzel, DROP COLUMN sonstige_taetigkeiten,
    DROP COLUMN fortsetzung_unterricht, DROP COLUMN neuer_unterricht, DROP COLUMN wpu,
    DROP COLUMN team_mitarbeit, DROP COLUMN interessen, DROP COLUMN wuensche_raeume,
    DROP COLUMN ki_raum_regel, DROP COLUMN ki_aufsicht_regel, DROP COLUMN ki_sperrzeiten,
    DROP COLUMN ki_wunsch_klassen_behalten, DROP COLUMN ki_wunsch_klassen_neu,
    DROP COLUMN ki_wunsch_faecher, DROP COLUMN ki_freie_tage, DROP COLUMN status,
    DROP COLUMN kommentar_zweigleitung;
ALTER TABLE einsatzwuensche ADD PRIMARY KEY (user_id, school_year);

-- +goose Down
-- Nur die Gestalt von 061, damit sich die Migration wiederholen lässt; Gelöschtes kommt nicht zurück.
DROP INDEX users_kuerzel_einmalig;
DROP INDEX users_adresse_einmalig;
ALTER TABLE users ALTER COLUMN kuerzel DROP NOT NULL;
UPDATE users SET email = LOWER(kuerzel) || '@import.local' WHERE email IS NULL;
UPDATE users SET email = 'deleted_' || id || '_' || email WHERE deleted_at IS NOT NULL;
ALTER TABLE users ALTER COLUMN email SET NOT NULL;
ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email);
CREATE TABLE teacher_codes (email TEXT PRIMARY KEY, code TEXT NOT NULL);
INSERT INTO teacher_codes (email, code) SELECT email, kuerzel FROM users WHERE deleted_at IS NULL;
CREATE TABLE teacher_profiles (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    interested_in JSONB NOT NULL DEFAULT '[]',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE wishes_audit_log (
    id SERIAL PRIMARY KEY, wish_id INTEGER NOT NULL, changed_by_user_id INTEGER, old_class_id INTEGER,
    new_class_id INTEGER, old_priority INTEGER, new_priority INTEGER, action VARCHAR(20) NOT NULL DEFAULT 'UPDATE',
    action_timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(), old_subject_id TEXT, new_subject_id TEXT
);
ALTER TABLE wishes
    ADD COLUMN note TEXT, ADD COLUMN is_qualified BOOLEAN DEFAULT FALSE, ADD COLUMN version INTEGER NOT NULL DEFAULT 1;
ALTER TABLE einsatzwuensche DROP CONSTRAINT einsatzwuensche_pkey;
ALTER TABLE einsatzwuensche RENAME COLUMN grund TO stunden_reduziert;
ALTER TABLE einsatzwuensche RENAME COLUMN aufsichten TO wuensche_aufsichten;
ALTER TABLE einsatzwuensche RENAME COLUMN stundenplan TO wuensche_allgemein;
ALTER TABLE einsatzwuensche RENAME COLUMN hinweis TO sonstige_anmerkungen;
ALTER TABLE einsatzwuensche
    ADD COLUMN id SERIAL PRIMARY KEY, ADD COLUMN email TEXT, ADD COLUMN kuerzel TEXT, ADD COLUMN sonstige_taetigkeiten TEXT,
    ADD COLUMN fortsetzung_unterricht TEXT, ADD COLUMN neuer_unterricht TEXT, ADD COLUMN wpu TEXT,
    ADD COLUMN team_mitarbeit TEXT, ADD COLUMN interessen TEXT[], ADD COLUMN wuensche_raeume TEXT,
    ADD COLUMN ki_raum_regel TEXT, ADD COLUMN ki_aufsicht_regel TEXT, ADD COLUMN ki_sperrzeiten TEXT,
    ADD COLUMN ki_wunsch_klassen_behalten JSONB DEFAULT '[]'::jsonb, ADD COLUMN ki_wunsch_klassen_neu JSONB DEFAULT '[]'::jsonb,
    ADD COLUMN ki_wunsch_faecher JSONB DEFAULT '[]'::jsonb, ADD COLUMN ki_freie_tage JSONB DEFAULT '[]'::jsonb,
    ADD COLUMN status TEXT DEFAULT 'Neu', ADD COLUMN kommentar_zweigleitung TEXT;
UPDATE einsatzwuensche e SET email = u.email, kuerzel = u.kuerzel FROM users u WHERE u.id = e.user_id;
ALTER TABLE einsatzwuensche DROP COLUMN user_id;
ALTER TABLE einsatzwuensche RENAME TO wunschzettel;
CREATE UNIQUE INDEX idx_wunschzettel_email_school_year ON wunschzettel (email, school_year);
