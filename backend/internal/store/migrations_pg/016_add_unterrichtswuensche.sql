-- +goose Up
-- Create users table if not exists (per user prompt)
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email TEXT UNIQUE NOT NULL,
    kuerzel TEXT
);

-- Subjects Table
CREATE TABLE IF NOT EXISTS subjects (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    shortcut TEXT NOT NULL,
    is_specialty BOOLEAN DEFAULT FALSE
);

-- Classes Table
CREATE TABLE IF NOT EXISTS classes (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    grade_level INTEGER NOT NULL,
    school_type TEXT NOT NULL
);

-- Wishes Table
CREATE TABLE IF NOT EXISTS wishes (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    class_id INTEGER NOT NULL,
    subject_id INTEGER NOT NULL,
    priority INTEGER CHECK (priority BETWEEN 1 AND 3),
    note TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY(class_id) REFERENCES classes(id) ON DELETE CASCADE,
    FOREIGN KEY(subject_id) REFERENCES subjects(id) ON DELETE CASCADE,
    UNIQUE(user_id, class_id, subject_id)
);

-- Indexes for performance
CREATE INDEX IF NOT EXISTS idx_wishes_user_id ON wishes(user_id);
CREATE INDEX IF NOT EXISTS idx_wishes_class_id ON wishes(class_id);
CREATE INDEX IF NOT EXISTS idx_wishes_subject_id ON wishes(subject_id);

-- +goose Down
DROP TABLE IF EXISTS wishes;
DROP TABLE IF EXISTS classes;
DROP TABLE IF EXISTS subjects;
