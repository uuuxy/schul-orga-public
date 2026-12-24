-- +goose Up
CREATE TABLE IF NOT EXISTS bedarf (
    id TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    prefix TEXT NOT NULL,
    type TEXT NOT NULL,
    soll INTEGER NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE IF EXISTS bedarf;
