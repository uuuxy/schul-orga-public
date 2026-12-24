-- +goose Up
CREATE TABLE IF NOT EXISTS wunschzettel (
    id SERIAL PRIMARY KEY,
    kuerzel TEXT,
    email TEXT,
    stunden_reduziert TEXT,
    sonstige_taetigkeiten TEXT,
    klassenleitung TEXT,
    fortsetzung_unterricht TEXT,
    neuer_unterricht TEXT,
    wpu TEXT,
    ags TEXT,
    team_mitarbeit TEXT,
    interessen TEXT[],
    wuensche_allgemein TEXT,
    wuensche_raeume TEXT,
    wuensche_aufsichten TEXT,
    sonstige_anmerkungen TEXT,
    ki_raum_regel TEXT,
    ki_aufsicht_regel TEXT,
    ki_sperrzeiten TEXT,
    ki_wunsch_klassen_behalten JSONB DEFAULT '[]'::jsonb,
    ki_wunsch_klassen_neu JSONB DEFAULT '[]'::jsonb,
    ki_wunsch_faecher JSONB DEFAULT '[]'::jsonb,
    ki_freie_tage JSONB DEFAULT '[]'::jsonb,
    status TEXT DEFAULT 'Neu',
    kommentar_zweigleitung TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS wunschzettel;
