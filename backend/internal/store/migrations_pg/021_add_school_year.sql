-- +goose Up
ALTER TABLE wishes ADD COLUMN IF NOT EXISTS school_year VARCHAR(10) NOT NULL DEFAULT '25/26';
ALTER TABLE wunschzettel ADD COLUMN IF NOT EXISTS school_year VARCHAR(10) NOT NULL DEFAULT '25/26';

-- recreate unique constraint on wishes to include school_year
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_user_id_class_id_subject_id_key;
ALTER TABLE wishes ADD CONSTRAINT wishes_user_id_class_id_subject_id_year_key UNIQUE(user_id, class_id, subject_id, school_year);

-- +goose Down
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_user_id_class_id_subject_id_year_key;
ALTER TABLE wishes ADD CONSTRAINT wishes_user_id_class_id_subject_id_key UNIQUE(user_id, class_id, subject_id);

ALTER TABLE wishes DROP COLUMN IF EXISTS school_year;
ALTER TABLE wunschzettel DROP COLUMN IF EXISTS school_year;
