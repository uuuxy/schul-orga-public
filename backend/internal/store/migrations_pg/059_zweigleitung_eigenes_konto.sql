-- +goose Up
-- +goose StatementBegin
-- Die Zweigleitung meldet sich mit ihrem Schulkonto an (docs/OFFEN.md, Entscheidung vom
-- 24.12.2026). Sitzungen, die noch über das gemeinsame Passwort entstanden sind, enden damit
-- sofort: Die Rolle „branch_manager“ gibt es nicht mehr, sie gälten sonst als Lehrkraft weiter.
DELETE FROM sessions WHERE role = 'branch_manager';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd
