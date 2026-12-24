-- +goose Up
-- Migration 033 dropped curriculum_hours_grade_branch_subject_id_key (UNIQUE)
-- but never re-created it. Without this index, ON CONFLICT in seeding fails
-- and curriculum_hours stays empty → teachers see no subjects in the matrix.

-- First, deduplicate any rows that may have been inserted without the constraint
DELETE FROM curriculum_hours a USING curriculum_hours b
WHERE a.id > b.id
  AND a.grade = b.grade
  AND a.branch = b.branch
  AND a.subject_id = b.subject_id;

-- Re-establish the UNIQUE constraint (required for ON CONFLICT upsert in seeding)
ALTER TABLE curriculum_hours
    ADD CONSTRAINT curriculum_hours_grade_branch_subject_id_key
    UNIQUE (grade, branch, subject_id);

-- Also restore the FK to subjects that was dropped in migration 033
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'curriculum_hours_subject_id_fkey'
          AND table_name = 'curriculum_hours'
    ) THEN
        ALTER TABLE curriculum_hours
            ADD CONSTRAINT curriculum_hours_subject_id_fkey
            FOREIGN KEY (subject_id) REFERENCES subjects(id) ON DELETE CASCADE;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_grade_branch_subject_id_key;
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_subject_id_fkey;
