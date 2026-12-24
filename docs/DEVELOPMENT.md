# Entwickeln

Die Regeln für den Code stehen in [CLAUDE.md](../CLAUDE.md), was offen ist, in
[OFFEN.md](OFFEN.md).

## 1. Starten

Gebraucht werden Go (Fassung laut `backend/go.mod`), Node 26, pnpm ab Fassung 10 (die im Projekt
festgelegte holt es selbst) und ein Postgres, entweder ein eigenes (Zugang in `backend/.env`
anpassen) oder das aus `docker compose up -d`.

```bash
cp .env.example backend/.env
docker compose up -d            # nur die Datenbank
cd backend && go run ./cmd/server
```

Der Server liest `.env` aus dem Ordner, in dem er startet, und bringt die Datenbank selbst auf den
neuesten Stand. In einem zweiten Fenster das Frontend, es reicht `/api` an Port 8080 weiter:

```bash
cd frontend && pnpm install && pnpm dev     # http://localhost:5173
```

Mit `DISABLE_AUTH=true` meldet sich jeder Name mit beliebigem Passwort an. `admin` ist die
Schulleitung (`ADMIN_EMAILS`), alle anderen sind Lehrkräfte. Verschickt wird mit `SMTP_HOST=mock`
nichts; die Mails stehen in der Tabelle `mail_queue`.

## 2. Prüfen

Einmal je Arbeitsplatz `./scripts/install-hooks.sh`, dann prüft Git vor jedem Commit und jedem Push
selbst. Was dabei läuft und welche Regeln ein Test festhält, steht in
[CLAUDE.md](../CLAUDE.md), Abschnitte 3 bis 5.

```bash
cd frontend && pnpm check && pnpm lint && pnpm test -- run
cd backend  && go vet ./... && ../scripts/go-test.sh
./scripts/e2e.sh                            # alle Abläufe im Browser
./scripts/e2e.sh e2e/absenden.spec.ts       # nur einer
```

## 3. Datenbank ändern

Eine neue Datei in `backend/internal/store/migrations_pg/`, fortlaufend nummeriert, mit
`-- +goose Up` und `-- +goose Down`. Der Server wendet sie beim Start an, die Tests ebenso. Eine
Migration, die schon auf einem Server gelaufen ist, wird nicht mehr geändert; es kommt eine neue.
Wer Daten umbaut, schreibt einen Test dazu (Vorbild: `store/migration_061_test.go`).

## 4. Typen der Schnittstelle

`frontend/src/lib/models/api.gen.ts` schreibt ein Go-Test aus dem Code. War die Datei veraltet, ist
er einmal rot und beim nächsten Lauf grün:

```bash
cd backend && go test ./internal/qualitaet -run TypenDerSchnittstelle
```

## 5. Lasttest

100 Lehrkräfte und die Schulleitung gleichzeitig, gegen einen Server auf dem eigenen Rechner:

```bash
LOGIN_RATE_LIMIT=300 go run ./cmd/server    # im Ordner backend
k6 run scripts/lasttest.js
```

Bestanden heißt: keine Fehler, 95 von 100 Antworten unter einer halben Sekunde. Am 24.12.2026 waren
es 27 Millisekunden.
