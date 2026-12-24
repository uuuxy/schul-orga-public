-- +goose Up
-- +goose StatementBegin
CREATE TABLE teacher_codes (
    email VARCHAR(255) PRIMARY KEY,
    code VARCHAR(10) NOT NULL
);

-- Die Liste, die hier stand, kommt aus dem Import (Einstellungen → Lehrkräfte); 062 entfernt die Tabelle.
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE teacher_codes;
-- +goose StatementEnd
