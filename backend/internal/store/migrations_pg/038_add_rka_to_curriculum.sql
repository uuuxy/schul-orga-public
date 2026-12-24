-- +goose Up
-- +goose StatementBegin
INSERT INTO curriculum_hours (branch, grade, subject_id, hours_per_week)
SELECT branch, grade, 'RKA', hours_per_week
FROM curriculum_hours
WHERE subject_id = 'REV'
ON CONFLICT (branch, grade, subject_id) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM curriculum_hours
WHERE subject_id = 'RKA' AND EXISTS (
    SELECT 1 FROM curriculum_hours rev
    WHERE rev.subject_id = 'REV' 
      AND rev.branch = curriculum_hours.branch 
      AND rev.grade = curriculum_hours.grade
);
-- +goose StatementEnd