-- +goose Up
-- +goose StatementBegin
-- Delete wishes that are associated with the PFL test account
DELETE FROM wishes WHERE user_id = (SELECT id FROM users WHERE kuerzel = 'PFL');

-- Delete teacher qualifications associated with the PFL test account
DELETE FROM teacher_qualifications WHERE user_id IN (SELECT id FROM users WHERE kuerzel = 'PFL');

-- Delete the PFL test user
DELETE FROM users WHERE kuerzel = 'PFL';

-- Also ensure 'PFL' does not remain inside interested_teachers or anything similar
-- Note: Interested_teachers are dynamically constructed from qualifications in views
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Cannot undo a deletion cleanly without the original backup data.
-- +goose StatementEnd
