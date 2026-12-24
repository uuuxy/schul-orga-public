-- +goose Up
CREATE TABLE IF NOT EXISTS curriculum_hours (
    id SERIAL PRIMARY KEY,
    grade INT NOT NULL CHECK (grade >= 5 AND grade <= 10),
    branch VARCHAR(10) NOT NULL CHECK (branch IN ('G', 'R', 'H')),
    subject_id INT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    hours_per_week INT NOT NULL CHECK (hours_per_week >= 1),
    UNIQUE(grade, branch, subject_id)
);

-- +goose Down
DROP TABLE IF EXISTS curriculum_hours;
