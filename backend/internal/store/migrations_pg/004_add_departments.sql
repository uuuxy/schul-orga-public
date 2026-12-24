-- +goose Up
-- +goose StatementBegin
CREATE TABLE departments (
    id VARCHAR(50) PRIMARY KEY, -- e.g. "unterstufe"
    name VARCHAR(100) NOT NULL, -- e.g. "Unterstufe"
    manager_email VARCHAR(255) NOT NULL,
    description VARCHAR(255)
);

-- Seed initial data will be handled by application sync logic
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE departments;
-- +goose StatementEnd
