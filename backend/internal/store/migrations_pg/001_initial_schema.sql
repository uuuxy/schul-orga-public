-- +goose Up
-- Tasks Table
CREATE TABLE IF NOT EXISTS tasks (
    id SERIAL PRIMARY KEY,
    title TEXT,
    description TEXT,
    class TEXT,
    teacher_code TEXT,
    category TEXT,
    requestor_email TEXT,
    status TEXT,
    created_at TIMESTAMPTZ,
    decision_at TIMESTAMPTZ,
    details TEXT,
    due_date TIMESTAMPTZ,
    rejection_reason TEXT,
    archived_at TIMESTAMPTZ,
    internal_notes TEXT,
    approval_token TEXT,
    approval_token_expires TIMESTAMPTZ,
    tracking_token TEXT,
    schedule_matched BOOLEAN DEFAULT FALSE,
    compliance_verified BOOLEAN DEFAULT FALSE,
    calendar_exported_at TIMESTAMPTZ
);

-- Categories Table
CREATE TABLE IF NOT EXISTS categories (
    id SERIAL PRIMARY KEY,
    name TEXT,
    color TEXT
);

-- Task Approvals Table
CREATE TABLE IF NOT EXISTS task_approvals (
    id SERIAL PRIMARY KEY,
    task_id INTEGER,
    role TEXT,
    email TEXT,
    status TEXT,
    token TEXT,
    created_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    comment TEXT,
    FOREIGN KEY(task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

-- Sessions Table
CREATE TABLE IF NOT EXISTS sessions (
    token TEXT PRIMARY KEY,
    expiry TIMESTAMPTZ,
    csrf_token TEXT,
    csrf_expiry TIMESTAMPTZ,
    email TEXT,
    role TEXT
);

-- Rate Limits Table
CREATE TABLE IF NOT EXISTS rate_limits (
    key TEXT PRIMARY KEY,
    count INTEGER,
    window_start TIMESTAMPTZ
);

-- Attachments Table
CREATE TABLE IF NOT EXISTS attachments (
    id SERIAL PRIMARY KEY,
    task_id INTEGER,
    filename TEXT,
    path TEXT,
    file_type TEXT,
    created_at TIMESTAMPTZ,
    FOREIGN KEY(task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

-- Mail Queue Table
CREATE TABLE IF NOT EXISTS mail_queue (
    id SERIAL PRIMARY KEY,
    recipient TEXT NOT NULL,
    subject TEXT NOT NULL,
    body TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'PENDING',
    retries INTEGER DEFAULT 0,
    last_error TEXT,
    next_attempt_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_name ON categories(name);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
CREATE INDEX IF NOT EXISTS idx_tasks_due_date ON tasks(due_date);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_category ON tasks(category);
CREATE INDEX IF NOT EXISTS idx_tasks_class_due_date_status ON tasks(class, due_date, status);

-- Seed Categories (Idempotent)
INSERT INTO categories (name, color) VALUES 
('Unterrichtsgang', '#4285F4'),
('Ausflug', '#4285F4'),
('Veranstaltung', '#9C27B0'),
('Sonstiges', '#FBBC05'),
('Weihnachtsfeier', '#EA4335'),
('Raumänderung', '#FF9800'),
('Mitteilung an die Planung', '#0EA5E9'),
('Unterrichtsbesuch', '#10B981')
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS mail_queue;
DROP TABLE IF EXISTS attachments;
DROP TABLE IF EXISTS rate_limits;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS task_approvals;
DROP TABLE IF EXISTS categories;
DROP TABLE IF EXISTS tasks;
