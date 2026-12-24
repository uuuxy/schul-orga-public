-- +goose Up
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_user_id_class_id_subject_id_key;
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_user_id_class_id_subject_id_year_key;
ALTER TABLE wishes
    ADD CONSTRAINT wishes_user_id_class_id_subject_id_year_key
    UNIQUE (user_id, class_id, subject_id, school_year);

-- +goose Down
ALTER TABLE wishes DROP CONSTRAINT IF EXISTS wishes_user_id_class_id_subject_id_year_key;
ALTER TABLE wishes
    ADD CONSTRAINT wishes_user_id_class_id_subject_id_key
    UNIQUE (user_id, class_id, subject_id);
