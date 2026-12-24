-- +goose Up
-- Stellen mit Person und Vertretung (docs/OFFEN.md, Schritt 8): Eine Stelle hat ihre Person
-- (manager_email) und eine Vertretung; beide bekommen die Mails einer Beteiligung und können für
-- die Stelle antworten. Die Beteiligung hält beide Adressen fest, wie sie beim Anfragen galten.
ALTER TABLE departments ADD COLUMN vertretung_email TEXT NOT NULL DEFAULT '';
ALTER TABLE task_approvals ADD COLUMN vertretung TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE task_approvals DROP COLUMN vertretung;
ALTER TABLE departments DROP COLUMN vertretung_email;
