# Aufbau

Ein Go-Server liefert die Schnittstelle unter `/api` und das gebaute Frontend aus. Daneben läuft nur
PostgreSQL. Anhänge liegen als Dateien im Ordner `UPLOAD_DIR`.

## Backend (`backend/internal/`)

| Ordner | Zuständig für |
| ------ | ------------- |
| `domain` | Begriffe und Regeln ohne Datenbank: Rechte am Antrag (`antragsrechte.go`), Stand (`antragsphase.go`), Verlauf, wen ein Ereignis erreicht (`meldung.go`) |
| `store` | alle SQL-Abfragen, Migrationen in `migrations_pg/` |
| `api` | die Handler: `tasks` (Anträge), `approvals` (Stellen und Links), `kollegium`, `uploads`, `live`, `auth`, dazu Planung und Einstellungen |
| `stunden` | Jahrgang, Bedarf und Vorschlag der Planung, reine Rechnung |
| `mail`, `worker` | Mails gestalten, einreihen und verschicken, bei Störungen mehr als einen Tag lang |
| `kalender` | der wöchentliche Export der Schultermine |
| `qualitaet` | die Ratschen: Dateigröße, Komplexität, Typen der Schnittstelle |

Die Routen stehen in `backend/cmd/server/routes_*.go`, ebenso die Aufgaben, die von selbst laufen:
archivieren, löschen, Mails (`server_jobs.go`).

## Frontend (`frontend/src/`)

| Ordner | Zuständig für |
| ------ | ------------- |
| `routes` | die Seiten; unter `(app)` mit Navigation, daneben Anmeldung, Formular und die Seiten hinter den Links |
| `lib/components` | Bausteine je Bereich, gemeinsame in `ui` und `shell` |
| `lib/api` | alle Anfragen an den Server, gebündelt je Sache, und die Live-Verbindung |
| `lib/state` | was mehrere Seiten teilen: Anmeldung, Eingang, Kategorien, Matrix |
| `lib/logic`, `lib/utils` | Regeln der Formulare, Datum, Stunden, Klassen |
| `lib/models` | Typen; `api.gen.ts` schreibt ein Go-Test |

## Der Weg eines Antrags

1. Die Lehrkraft schickt das Formular ab. Bricht die Verbindung ab, wartet es und sendet von selbst;
   eine Kennung je Einreichung verhindert, dass der Antrag doppelt ankommt.
2. Der Server trägt die Stellen ein, die zur Kategorie gehören, bei Klassen die Leitungen aller
   betroffenen Zweige, und schreibt ihnen eine Mail mit Link.
3. Solange eine Stelle antworten muss, ist der Antrag „In Abstimmung“, danach „Zur Entscheidung“.
4. Die Schulleitung entscheidet. Die Lehrkraft bekommt eine Mail, der Verlauf hält alles fest.
5. Sieben Tage nach dem Termin kommt der Antrag ins Archiv, ein Jahr später wird er gelöscht.

Was jemand an einem Antrag darf, entscheidet eine einzige Funktion (`domain.RechteAmAntrag`), und
jede Änderung meldet eine einzige Stelle weiter (`api/tasks/melder.go`): an die offenen Fenster und
per Mail.

## Der Weg der Planung

Vorbereiten (Klassen, Kurse, Fächer) → Abfrage (Einsatzwünsche der Lehrkräfte) → Verteilen
(Cockpit mit Matrix und Vorschlag) → Veröffentlichen (jede Lehrkraft sieht ihren Unterricht).
Geplant werden die Jahrgänge 5 bis 13. Was eine Klasse an Stunden hat, sagt die Stundentafel; die
Oberstufe hat statt Klassen Kurse, und jeder bringt seine Stunden mit (`domain/oberstufe.go`).
