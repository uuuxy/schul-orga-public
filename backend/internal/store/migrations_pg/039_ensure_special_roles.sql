-- +goose Up
-- +goose StatementBegin
-- Ensure that special roles like Klassenlehrer, Ganztag, and Tutor are marked correctly
UPDATE subjects 
SET is_special_role = true 
WHERE id IN ('KL', 'GTAB', 'TUT');

-- Also clean up any possible aliases if they exist
UPDATE subjects 
SET is_special_role = true 
WHERE name IN ('Klassenlehrer', 'Ganztag', 'Tutorium / Tutor');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE subjects 
SET is_special_role = false 
WHERE id IN ('KL', 'GTAB', 'TUT');
-- +goose StatementEnd
