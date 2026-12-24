-- +goose Up
-- +goose StatementBegin
-- Rename category "Ausflug" to "Tagesexkursion" across all relevant tables.
UPDATE tasks SET category = 'Tagesexkursion' WHERE category = 'Ausflug';
UPDATE categories SET name = 'Tagesexkursion' WHERE name = 'Ausflug';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tasks SET category = 'Ausflug' WHERE category = 'Tagesexkursion';
UPDATE categories SET name = 'Ausflug' WHERE name = 'Tagesexkursion';
-- +goose StatementEnd
