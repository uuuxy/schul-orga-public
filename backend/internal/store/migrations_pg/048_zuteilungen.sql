-- +goose Up
-- +goose StatementBegin
-- Zuteilung als eigene Sache: Wer welches Fach in welcher Klasse unterrichtet, steht nicht
-- mehr als Merkmal am Wunsch, sondern in einer eigenen Tabelle. Eine Zuteilung braucht
-- keinen Wunsch, und eine Zuteilung verändert keinen Wunsch (docs/OFFEN.md, Schritt 5).
-- Mehrere Lehrkräfte je Klasse und Fach sind erlaubt (geteilte Gruppen, Religion, Sport).
CREATE TABLE IF NOT EXISTS zuteilungen (
    id          SERIAL PRIMARY KEY,
    school_year VARCHAR(10) NOT NULL,
    class_id    INTEGER NOT NULL REFERENCES classes(id) ON DELETE CASCADE,
    subject_id  TEXT NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    herkunft    TEXT NOT NULL CHECK (herkunft IN ('vorschlag', 'hand')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (school_year, class_id, subject_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_zuteilungen_jahr ON zuteilungen (school_year);

INSERT INTO zuteilungen (school_year, class_id, subject_id, user_id, herkunft)
SELECT school_year, class_id, subject_id, user_id,
       CASE WHEN assigned_by = 'admin' THEN 'hand' ELSE 'vorschlag' END
FROM wishes
WHERE is_assigned
ON CONFLICT DO NOTHING;

DROP INDEX IF EXISTS idx_wishes_is_assigned;
ALTER TABLE wishes DROP COLUMN IF EXISTS assigned_by;
ALTER TABLE wishes DROP COLUMN IF EXISTS is_assigned;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE wishes ADD COLUMN IF NOT EXISTS is_assigned BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE wishes ADD COLUMN IF NOT EXISTS assigned_by TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_wishes_is_assigned ON wishes(is_assigned) WHERE is_assigned = TRUE;

UPDATE wishes w
SET is_assigned = TRUE,
    assigned_by = CASE WHEN z.herkunft = 'hand' THEN 'admin' ELSE 'auto' END
FROM zuteilungen z
WHERE z.school_year = w.school_year AND z.class_id = w.class_id
  AND z.subject_id = w.subject_id AND z.user_id = w.user_id;

DROP TABLE IF EXISTS zuteilungen;
-- +goose StatementEnd
