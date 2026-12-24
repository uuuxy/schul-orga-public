-- +goose Up
-- +goose StatementBegin
-- Meldungen folgen dem Protokoll (docs/OFFEN.md, Schritt 8): Jedes neue Ereignis im Verlauf legt
-- in derselben Transaktion eine offene Meldung an, der Melder verschickt Mails und
-- Live-Aktualisierung und löscht sie dann. Eine Warteschlange statt eines Zählers, weil
-- gleichzeitige Transaktionen ihre Ereignisse nicht in der Reihenfolge der Nummern festschreiben.
-- Ereignisse von vor dieser Migration lösen keine Mails aus.
CREATE TABLE offene_meldungen (
    ereignis_id BIGINT PRIMARY KEY REFERENCES task_ereignisse(id) ON DELETE CASCADE
);
CREATE FUNCTION meldung_oeffnen() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO offene_meldungen (ereignis_id) VALUES (NEW.id);
    RETURN NEW;
END;
$$;
CREATE TRIGGER meldung_oeffnen AFTER INSERT ON task_ereignisse
    FOR EACH ROW EXECUTE FUNCTION meldung_oeffnen();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER meldung_oeffnen ON task_ereignisse;
DROP FUNCTION meldung_oeffnen();
DROP TABLE offene_meldungen;
-- +goose StatementEnd
