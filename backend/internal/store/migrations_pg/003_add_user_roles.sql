-- +goose Up
-- +goose StatementBegin
CREATE TABLE user_roles (
    email VARCHAR(255) PRIMARY KEY,
    role VARCHAR(50) NOT NULL
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE user_roles;
-- +goose StatementEnd
