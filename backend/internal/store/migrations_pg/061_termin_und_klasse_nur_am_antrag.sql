-- +goose Up
-- Termin und Klasse stehen nur noch am Antrag (due_date, class), nicht ein zweites Mal in den
-- Angaben des Formulars (details). Fehlt der Termin am Antrag, kommt er von dort. Dazu wird in den
-- Texten wieder Text, was der HTML-Filter maskiert hatte: „Kunst &amp; Musik“ statt „Kunst & Musik“.

UPDATE tasks SET
    title = replace(replace(replace(replace(replace(title, '&lt;', '<'), '&gt;', '>'), '&#34;', '"'), '&#39;', ''''), '&amp;', '&'),
    description = replace(replace(replace(replace(replace(description, '&lt;', '<'), '&gt;', '>'), '&#34;', '"'), '&#39;', ''''), '&amp;', '&'),
    class = replace(replace(class, '&#39;', ''''), '&amp;', '&')
WHERE concat(title, description, class) LIKE '%&%;%';

-- +goose StatementBegin
DO $$
DECLARE
    antrag record;
    angaben jsonb;
BEGIN
    FOR antrag IN SELECT id, details FROM tasks WHERE details LIKE '{%' LOOP
        BEGIN
            angaben := replace(replace(replace(replace(replace(antrag.details::jsonb::text,
                '&lt;', '<'), '&gt;', '>'), '&#34;', '\"'), '&#39;', ''''), '&amp;', '&')::jsonb;
            -- „Keine Vertretung“ fragte die Stunde als einzige unter eigenem Namen ab.
            IF angaben->>'mitteilung_type' = 'keine_vertretung' AND angaben->>'keine_vertretung_stunde' <> '' THEN
                angaben := angaben || jsonb_build_object('is_single_hour', true, 'single_hour', angaben->>'keine_vertretung_stunde');
            END IF;
            UPDATE tasks SET
                due_date = COALESCE(due_date, NULLIF(angaben->>'date', '')::date),
                details = (angaben - ARRAY['date', 'day_of_week', 'intent', 'target_groups', 'class_or_course', 'class_name',
                    'deadline_confirmed', 'keine_vertretung_stunde'])::text
            WHERE id = antrag.id;
        EXCEPTION WHEN data_exception THEN
            NULL; -- Was sich nicht lesen lässt, bleibt stehen, wie es ist.
        END;
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
SELECT 1;
