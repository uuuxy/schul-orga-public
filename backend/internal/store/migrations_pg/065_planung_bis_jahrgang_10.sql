-- +goose Up
-- Die Planung reicht von Jahrgang 5 bis 10. Klassen der Oberstufe ließen sich hier nie anlegen, nur die
-- Stundentafel kannte sie.
DELETE FROM curriculum_hours WHERE grade > 10;
UPDATE subjects SET name = 'Klassenleitung' WHERE id = 'KL';

-- Ein früherer Import legte je Lehrkraft ihre ganze Liste als ein einziges Fach an („BIO,CH“), dazu die
-- Überschrift der Spalte. Jede bekommt ihre Fächer einzeln, die Listen fallen weg.
INSERT INTO teacher_qualifications (user_id, subject_id)
SELECT DISTINCT q.user_id, f.id
FROM teacher_qualifications q
CROSS JOIN UNNEST(STRING_TO_ARRAY(q.subject_id, ',')) AS teil(kennung)
JOIN subjects f ON f.id = TRIM(teil.kennung)
WHERE q.subject_id LIKE '%,%'
ON CONFLICT DO NOTHING;
DELETE FROM subjects WHERE id LIKE '%,%' OR id = 'LEH_Faecher';

-- +goose Down
-- Gelöschtes kommt nicht zurück.
UPDATE subjects SET name = 'Klassenlehrer' WHERE id = 'KL';
