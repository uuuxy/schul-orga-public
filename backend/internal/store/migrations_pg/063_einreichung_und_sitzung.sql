-- +goose Up
-- einreichung: die Nummer, die das Formular einem Antrag vor dem ersten Absenden gibt. Kommt er mit
-- ihr ein zweites Mal an, weil die Antwort unterwegs verloren ging, ist es derselbe, kein neuer.
ALTER TABLE tasks ADD COLUMN einreichung TEXT UNIQUE;
-- hochgeladen_von: An einen Antrag hängen lässt sich nur, was man selbst hochgeladen hat.
ALTER TABLE attachments ADD COLUMN hochgeladen_von TEXT NOT NULL DEFAULT '';
-- Die Rolle gilt aus user_roles, und beide Schlüssel einer Sitzung laufen zusammen ab.
ALTER TABLE sessions DROP COLUMN role, DROP COLUMN csrf_expiry;

-- +goose Down
DELETE FROM sessions;
ALTER TABLE sessions ADD COLUMN role TEXT, ADD COLUMN csrf_expiry TIMESTAMPTZ;
ALTER TABLE attachments DROP COLUMN hochgeladen_von;
ALTER TABLE tasks DROP COLUMN einreichung;
