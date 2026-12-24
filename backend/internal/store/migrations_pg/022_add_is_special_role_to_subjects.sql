-- +goose Up
-- +goose StatementBegin
ALTER TABLE subjects ADD COLUMN IF NOT EXISTS is_special_role BOOLEAN DEFAULT FALSE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE subjects DROP COLUMN IF EXISTS is_special_role;
-- +goose StatementEnd
