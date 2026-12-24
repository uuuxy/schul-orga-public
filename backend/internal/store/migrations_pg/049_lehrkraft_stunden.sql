-- +goose Up
-- +goose StatementBegin
-- Die eine Stundenquelle (docs/OFFEN.md, Schritt 4): Deputat und Reduzierung als Zahlen am
-- Datensatz der Einsatzwünsche. stunden_reduziert bleibt als Grund der Reduzierung (Freitext).
-- Ein Deputat gibt es erst, wenn die Lehrkraft es angibt; vorher rechnete der Code mit 28.
ALTER TABLE wunschzettel ADD COLUMN IF NOT EXISTS deputat NUMERIC(4,1)
    CHECK (deputat >= 0 AND deputat <= 40);
ALTER TABLE wunschzettel ADD COLUMN IF NOT EXISTS reduzierung NUMERIC(4,1) NOT NULL DEFAULT 0
    CHECK (reduzierung >= 0 AND reduzierung <= 40);

-- Altbestand: die erste Zahl aus dem Freitext, „2,5 Std. Personalrat“ wird 2,5.
UPDATE wunschzettel
SET reduzierung = LEAST(40, REPLACE(SUBSTRING(stunden_reduziert FROM '[0-9]+(?:[.,][0-9]+)?'), ',', '.')::NUMERIC)
WHERE stunden_reduziert ~ '[0-9]';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE wunschzettel DROP COLUMN IF EXISTS reduzierung;
ALTER TABLE wunschzettel DROP COLUMN IF EXISTS deputat;
-- +goose StatementEnd
