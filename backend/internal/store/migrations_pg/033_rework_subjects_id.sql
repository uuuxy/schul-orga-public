-- +goose Up
-- +goose StatementBegin

-- 1. Vorab-Map anlegen um int-id mit shortcut zu ersetzen
-- Da SQLite/Postgres keine dynamischen alters m�gen ohne cascades, tun wir dies manuell.
ALTER TABLE wishes ADD COLUMN new_subject_id TEXT;
UPDATE wishes SET new_subject_id = (SELECT shortcut FROM subjects WHERE id = wishes.subject_id);

ALTER TABLE teacher_qualifications ADD COLUMN new_subject_id TEXT;
UPDATE teacher_qualifications SET new_subject_id = (SELECT shortcut FROM subjects WHERE id = teacher_qualifications.subject_id);


ALTER TABLE curriculum_hours ADD COLUMN new_subject_id TEXT;
UPDATE curriculum_hours SET new_subject_id = (SELECT shortcut FROM subjects WHERE id = curriculum_hours.subject_id);

ALTER TABLE wishes_audit_log ADD COLUMN new_old_subject_id TEXT;
ALTER TABLE wishes_audit_log ADD COLUMN new_new_subject_id TEXT;
UPDATE wishes_audit_log SET new_old_subject_id = (SELECT shortcut FROM subjects WHERE id = wishes_audit_log.old_subject_id);
UPDATE wishes_audit_log SET new_new_subject_id = (SELECT shortcut FROM subjects WHERE id = wishes_audit_log.new_subject_id);

-- Drop Foreign Keys & Constraints
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_subject_id_fkey cascade;
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_user_id_class_id_subject_id_key cascade;
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_user_id_class_id_subject_id_year_key cascade;
DROP INDEX IF EXISTS idx_wishes_subject_id;

ALTER TABLE teacher_qualifications DROP CONSTRAINT IF EXISTS teacher_qualifications_subject_id_fkey cascade;
ALTER TABLE teacher_qualifications DROP CONSTRAINT IF EXISTS teacher_qualifications_pkey cascade;


ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_subject_id_fkey cascade;
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_grade_branch_subject_id_key cascade;

-- Remove old subject_id columns and rename new text columns
ALTER TABLE wishes DROP COLUMN subject_id;
ALTER TABLE wishes RENAME COLUMN new_subject_id TO subject_id;

ALTER TABLE teacher_qualifications DROP COLUMN subject_id;
ALTER TABLE teacher_qualifications RENAME COLUMN new_subject_id TO subject_id;


ALTER TABLE curriculum_hours DROP COLUMN subject_id;
ALTER TABLE curriculum_hours RENAME COLUMN new_subject_id TO subject_id;

ALTER TABLE wishes_audit_log DROP COLUMN old_subject_id;
ALTER TABLE wishes_audit_log RENAME COLUMN new_old_subject_id TO old_subject_id;
ALTER TABLE wishes_audit_log DROP COLUMN new_subject_id;
ALTER TABLE wishes_audit_log RENAME COLUMN new_new_subject_id TO new_subject_id;

-- Fix Subjects Table
ALTER TABLE subjects DROP CONSTRAINT IF EXISTS subjects_pkey CASCADE;
ALTER TABLE subjects ADD PRIMARY KEY (shortcut);
ALTER TABLE subjects DROP COLUMN id CASCADE;
ALTER TABLE subjects RENAME COLUMN shortcut TO id;

-- Re-establish Foreign Keys & Constraints (with cascade)
ALTER TABLE wishes ADD CONSTRAINT wishes_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE;
CREATE INDEX idx_wishes_subject_id ON wishes(subject_id);
ALTER TABLE wishes ADD CONSTRAINT wishes_user_id_class_id_subject_id_key UNIQUE(user_id, class_id, subject_id);

ALTER TABLE teacher_qualifications ADD CONSTRAINT teacher_qualifications_subject_id_fkey FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE;
ALTER TABLE teacher_qualifications ADD PRIMARY KEY (user_id, subject_id);


-- +goose StatementEnd
