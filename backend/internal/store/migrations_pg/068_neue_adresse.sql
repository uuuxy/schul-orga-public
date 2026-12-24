-- +goose Up
-- +goose StatementBegin
-- Bekommt eine Lehrkraft eine neue Adresse (Einstellungen → Lehrkräfte), gehören ihr auch die alten
-- Einträge im Verlauf weiter: An der Adresse hängt, von wem ein Eintrag kommt. Alles andere am
-- Protokoll bleibt unveränderlich.
CREATE OR REPLACE FUNCTION task_ereignisse_unveraenderlich() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF (NEW.id, NEW.task_id, NEW.art, NEW.stelle, NEW.text, NEW.zeit)
        IS DISTINCT FROM (OLD.id, OLD.task_id, OLD.art, OLD.stelle, OLD.text, OLD.zeit) THEN
        RAISE EXCEPTION 'task_ereignisse: Das Protokoll wird ergänzt, nicht geändert';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION task_ereignisse_unveraenderlich() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'task_ereignisse: Das Protokoll wird ergänzt, nicht geändert';
END;
$$;
-- +goose StatementEnd
