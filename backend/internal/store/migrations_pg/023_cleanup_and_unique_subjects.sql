-- +goose Up
-- +goose StatementBegin
WITH min_ids AS (
    SELECT MIN(id) as keep_id, shortcut
    FROM subjects
    GROUP BY shortcut
),
updated_wishes AS (
    UPDATE wishes w
    SET subject_id = m.keep_id
    FROM subjects s
    JOIN min_ids m ON s.shortcut = m.shortcut
    WHERE w.subject_id = s.id
      AND s.id != m.keep_id
),
updated_teacher_quals AS (
    UPDATE teacher_qualifications tq
    SET subject_id = m.keep_id
    FROM subjects s
    JOIN min_ids m ON s.shortcut = m.shortcut
    WHERE tq.subject_id = s.id
      AND s.id != m.keep_id
)
DELETE FROM subjects
WHERE id NOT IN (SELECT MIN(id) FROM subjects GROUP BY shortcut);

ALTER TABLE subjects DROP CONSTRAINT IF EXISTS subjects_shortcut_key;
ALTER TABLE subjects ADD CONSTRAINT subjects_shortcut_key UNIQUE (shortcut);

INSERT INTO subjects (shortcut, name, is_specialty, is_special_role) VALUES
('AL', 'Arbeitslehre', false, false),
('BBU', 'Berufliche Bildung / Berufsorientierung', false, false),
('BIO', 'Biologie', false, false),
('BVBO', 'Berufsvorbereitung und Berufsorientierung', false, false),
('CH', 'Chemie', false, false),
('D', 'Deutsch', false, false),
('DAZ', 'Deutsch als Zweitsprache', false, false),
('DSP', 'Darstellendes Spiel', true, false),
('DW', 'Digitale Welt', false, false),
('E', 'Englisch', false, false),
('ETHI', 'Ethik', false, false),
('F', 'Französisch', false, false),
('G', 'Geschichte', false, false),
('GEO', 'Geografie / Erdkunde', false, false),
('GTAB', 'Ganztagsangebot / Ganztagsbetreuung', false, true),
('INFO', 'Informatik', false, false),
('KU', 'Kunst', true, false),
('L', 'Latein', false, false),
('LBGL', 'Lernbereich Gesellschaftslehre', false, false),
('LBNW', 'Lernbereich Naturwissenschaften', false, false),
('LBÄB', 'Lernbereich Ästhetische Bildung', false, false),
('M', 'Mathematik', false, false),
('MU', 'Musik', true, false),
('PH', 'Physik', false, false),
('POWI', 'Politik und Wirtschaft', false, false),
('RBPP', 'Regelmäßiges Betriebspraktikum PUSCH', false, false),
('REV', 'Religion evangelisch', false, false),
('RKA', 'Religion katholisch', false, false),
('SPA', 'Spanisch', false, false),
('SPO', 'Sport', false, false),
('TUT', 'Tutorium / Tutor', false, true),
('WPU', 'Wahlpflichtunterricht', false, false),
('WU', 'Wahlunterricht', false, false),
('KL', 'Klassenlehrer', false, true)
ON CONFLICT (shortcut) DO UPDATE 
SET name = EXCLUDED.name, 
    is_specialty = EXCLUDED.is_specialty,
    is_special_role = EXCLUDED.is_special_role;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE subjects DROP CONSTRAINT IF EXISTS subjects_shortcut_key;
-- +goose StatementEnd
