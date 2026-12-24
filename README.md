# Schul-Orga

Anträge, Kalender und Unterrichtsverteilung einer Schule an einem Ort.

- **Lehrkräfte** stellen Anträge (Tagesexkursion, Veranstaltung, Raumänderung, Unterrichtsbesuch …),
  auch vom Handy, und verfolgen, was daraus wird. Für die Planung geben sie ihre Einsatzwünsche ab
  und sehen nach der Veröffentlichung ihren Unterricht.
- **Stellen** (Zweigleitung, Hausmeister, Technik …) bekommen eine Mail, wenn ein Antrag sie betrifft.
  Sie stimmen zu, melden einen Einwand oder fragen nach, über den Link in der Mail oder in der App.
- **Die Schulleitung** entscheidet im Eingang, behält alle Termine im Kalender und verteilt in der
  Planung den Unterricht: Klassen und Kurse, Einsatzwünsche, Vorschlag, Veröffentlichung.

Angemeldet wird sich mit dem Schulkonto, geprüft am Mailserver der Schule (IMAP). Alles läuft auf
dem eigenen Server, ohne Dienste Dritter.

## Technik

Go (chi, PostgreSQL) und Svelte 5 mit Tailwind 4 nach Material 3; Änderungen kommen über eine
Live-Verbindung sofort bei allen an.

## Dokumente

| Dokument | Wofür |
| -------- | ----- |
| [docs/BETRIEB.md](docs/BETRIEB.md) | Server einrichten, aktualisieren, sichern, wiederherstellen, Fehler finden |
| [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) | auf dem eigenen Rechner starten, prüfen, Datenbank ändern |
| [CLAUDE.md](CLAUDE.md) | Regeln für den Code und gemeinsame Bausteine, für Menschen wie KI-Agenten |
| [docs/OFFEN.md](docs/OFFEN.md) | was offen ist, was entschieden wurde und warum, und welche Wörter gelten |
| [docs/ERLEDIGT.md](docs/ERLEDIGT.md) | der abgearbeitete Fahrplan, zum Nachschlagen |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | wie das Programm aufgebaut ist |
| [docs/DATABASE.md](docs/DATABASE.md) | welche Tabelle was enthält |
| [docs/SECURITY_MODEL.md](docs/SECURITY_MODEL.md) | Anmeldung, Rechte, Schutzmaßnahmen |
| [docs/DSGVO_VERZEICHNIS.md](docs/DSGVO_VERZEICHNIS.md) | Verzeichnis nach Art. 30 DSGVO |
| [docs/PRUEFRASTER.md](docs/PRUEFRASTER.md) | womit neue Seiten geprüft werden |

## Eine neue Antragsart

Ohne eigenes Formular genügt Einstellungen → Kategorien: Name, Farbe, welche Stellen immer beteiligt
sind. Titel und Beschreibung fragt das Formular von selbst ab.

Mit eigenem Formular kommen diese Stellen dazu:

1. `frontend/src/lib/models/task.details.ts`: die Angaben als Typ mit leeren Startwerten.
2. `frontend/src/lib/logic/formulararten.ts`: Startwerte, Titel und ob die Klasse Pflicht ist.
3. `frontend/src/lib/components/form/arten/`: das Formular, eingehängt in `form/ArtFormular.svelte`.
4. `frontend/src/lib/utils/angaben.ts`: wie die Angaben im Antrag, auf den Seiten hinter den Links
   und im Druck heißen.
5. `backend/internal/domain/antragsarten.go`: der Name, der alles verbindet, und eine Migration, die
   die Kategorie anlegt.
6. `frontend/e2e/`: ein Ablauf vom Formular bis zum Eingang.

## Lizenz

Lizenziert unter der [EUPL-1.2](LICENSE). Die mitgelieferte Symbolschrift (Material Symbols von
Google) steht unter der [Apache-Lizenz 2.0](frontend/src/styles/schriften/LICENSE.txt), Roboto kommt
beim Installieren dazu und steht unter der SIL Open Font License 1.1.
