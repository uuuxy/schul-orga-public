-- +goose Up
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_grade_check;
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_branch_check;

ALTER TABLE curriculum_hours
    ADD CONSTRAINT curriculum_hours_grade_check
    CHECK (grade >= 5 AND grade <= 13);

ALTER TABLE curriculum_hours
    ADD CONSTRAINT curriculum_hours_branch_check
    CHECK (branch IN ('F', 'G', 'R', 'H', 'E1', 'E2', 'Q1', 'Q2', 'Q3', 'Q4'));

-- +goose Down
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_branch_check;
ALTER TABLE curriculum_hours DROP CONSTRAINT IF EXISTS curriculum_hours_grade_check;

ALTER TABLE curriculum_hours
    ADD CONSTRAINT curriculum_hours_grade_check
    CHECK (grade >= 5 AND grade <= 10);

ALTER TABLE curriculum_hours
    ADD CONSTRAINT curriculum_hours_branch_check
    CHECK (branch IN ('G', 'R', 'H'));
