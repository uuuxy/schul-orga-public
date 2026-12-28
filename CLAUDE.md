# schul-orga – Hausregeln

Für alle, die hier Code schreiben, Menschen wie KI-Agenten. Alles Offene steht nur in
[docs/OFFEN.md](docs/OFFEN.md), dazu Entscheidungen und Begriffe. Zu Beginn jeder Sitzung lesen
und mit `git log` abgleichen, erledigte Punkte im selben Commit streichen. Einen zweiten Ort für
Offenes gibt es nicht. „Schritt 5“ in einem Kommentar meint den abgearbeiteten Fahrplan in
[docs/ERLEDIGT.md](docs/ERLEDIGT.md); lesen muss man ihn nur, um etwas nachzuschlagen.

## 1. Was festgelegt ist

| Sache       | Regel |
| ----------- | ----- |
| Stack       | Go (chi, nur Postgres) und Svelte 5 mit Runes, Tailwind 4, Material 3 über Tokens. Paketmanager im Frontend ist **pnpm**. Migrationen nur in `backend/internal/store/migrations_pg/`. |
| Gestaltung  | Material 3, wie Google es vorgibt; wo die Vorgabe schweigt, wie Google es in seinen Apps (Gmail, Drive, Kalender) umsetzt. Keine eigenen Bedienmuster. |
| Farben      | Nur M3-Rollen aus `frontend/src/styles/theme.css` (`bg-surface`, `text-on-surface-variant`, `border-outline-variant`, `bg-primary` …). **Keine** Paletten-Klassen (`bg-green-600`, `text-gray-500` …), kein `white`/`black`. |
| Dateigröße  | Höchstens **200 Zeilen** je Datei, Frontend und Backend, Tests ausgenommen. Aufteilen nach Zuständigkeit: Teilkomponente, `{#snippet}`, ein Modul je Sache. |
| Komplexität | Kognitive Komplexität je Funktion höchstens **15** (SonarQube S3776). Zusammenhängende Prüfungen in einen Helfer ziehen, der die Fehlerantwort selbst schreibt. |
| Sprache     | Oberfläche, Kommentare und Doku auf Deutsch, Begriffe laut `docs/OFFEN.md` („Begriffe“). Commit-Nachrichten auf Englisch (Conventional Commits). |
| Produktion  | `util.IsProduction()` ist die einzige zulässige Produktions-Erkennung. |

## 2. Erst nachsehen, was es schon gibt

Vor jedem neuen Baustein, Helfer oder Endpunkt suchen, ob es das schon gibt. Zwei Wege zum
selben Zustand sind die teuerste Fehlerquelle: Der zweite Weg kennt die Regeln des ersten nicht.

```bash
ls frontend/src/lib/components/ui/ frontend/src/lib/components/shell/   # gemeinsame Bausteine
grep -rn "<Stichwort>" frontend/src --include="*.svelte" --include="*.ts"
grep -rn "<Funktionsname>" backend --include="*.go"
```

Gemeinsame Bausteine, die es schon gibt (Auswahl):

- **Rahmen:** `shell/MeineSeite` (eigene Seiten), `PageHeader` und `Reiter` (Seiten der
  Schulleitung), `LinkSeite` (hinter den Links aus Mails), `KontoMenue`, `Navigation` (Ziele in
  `shell/ziele.ts`), `Verbindungsleiste` (ohne Verbindung, neue Fassung).
- **Bedienen:** `Icon` (Material Symbols; ein neues Symbol kommt in `ui/iconNamen.ts`, danach
  `node scripts/iconschrift_holen.mjs`), `Button`, `Menue`, `Suchfeld`, `M3FilterChip` (Mehrfachwahl),
  `FilterAuswahl` (ein Filter mit mehreren Werten), `SegmentedToggle` (eine Wahl aus wenigen),
  `M3Switch`, `Dialog` auf `ModalWrapper` (natives `<dialog>`), `Snackbar`.
- **Zeigen:** `Liste` mit `ListenZeile`, `Zaehler`, `Aufklapper` (was nur manche lesen wollen),
  `Leerzustand`, `Ladezustand` (lädt, gescheitert mit „Erneut versuchen“). Eine Seite, die nicht
  laden konnte, sagt es, statt leer zu sein. Ist etwas anders als erwartet, bevor jemand
  weitermacht, sagt es `Hinweis`.
- **Antrag:** `task/Statusplakette`, `Terminmarke`, `Angaben` (was im Formular stand, gelesen in
  `utils/angaben.ts`), `AnhangListe`, `freigabe/FreigabeKarte`; das Detail der Schulleitung ist
  `InboxDetail` mit `AntragKopf` und `AntragAbschluss`. Ob noch zu entscheiden ist, sagt
  `istOffen(antrag)`.
- **Formular:** `FloatingLabelInput`/`FloatingLabelTextarea` (`hint` ist der Hilfstext unter dem
  Feld), `form/KlassenFeld`, `DatumFeld`, `ZeitFelder`, `StundenWahl`, `WahlFrage`. Eine Antragsart
  mit eigenem Formular steht in `logic/formulararten.ts` und `form/ArtFormular.svelte`.

Was sich bei anderen ändert, meldet `neuLadenBei(…)` (`api/live.svelte.ts`), die Antragsarten mit
Farbe hält `state/kategorien.svelte.ts`. Wer zum zweiten Mal dasselbe Markup schreibt, macht
daraus einen Baustein.

An den Server geht alles über `apiClient`, gebündelt je Sache (`api/planung.ts`,
`api/einstellungen.ts`, `api/taskService.ts`, `api/links.ts`). Was in der Antwort steht, sagen die
Typen in `models/api.gen.ts`: Ein Go-Test schreibt sie aus dem Code und wird einmal rot, wenn sie
veraltet waren (`go test ./internal/qualitaet -run TypenDerSchnittstelle`). Scheitert eine Anfrage,
ist `fehlertext(e, „sonst …“)` der Satz für den Menschen. Wer zum Kollegium gehört, steht nur in
`store/lehrkraefte.go`; Beispieldaten der Planung für Vitest liegen in `src/test/planung.ts`.

Im Backend liest `common.Lies` den Körper einer Anfrage und `common.Gescheitert` antwortet, wenn
etwas schiefging; beide schreiben die Fehlerantwort selbst. Einen Namen aus der Adresse, in dem ein
Schrägstrich stehen kann, liest `common.Pfadteil`. Mehrere Änderungen zusammen laufen in
`s.inTransaktion`, darin nie `s.db` benutzen; gesperrt wird immer in derselben Reihenfolge
(Abteilungen, Anträge nach Nummer, ihre Antworten), sonst blockieren sich zwei gegenseitig.
Welche Stellen ein Antrag braucht, sagt `tasks/beteiligung.go`, beim Einreichen wie beim Ändern.
Wen ein Ereignis an ihm erreicht, entscheidet `domain/meldung.go`, jede Mail ist eine
`mail.Nachricht`.

Es arbeiten viele zugleich: Wer ändert, was auch andere ändern können, schickt mit, was vorher auf
dem Bildschirm stand (`bisher`, `fassung`, `vorher`). Sieht es inzwischen anders aus, überschreibt
der Store nichts, sondern meldet `domain.ErrInzwischenAnders` (409, im Browser
`ApiError.isConflict`), und die Oberfläche zeigt, was jetzt gilt, ohne Eingetipptes zu verlieren.

Jedes Bedienelement hat am Handy 48 × 48 Pixel Tippfläche: `.btn-*`, `.m3-chip` oder
`.tippflaeche` legen sie über den Rand hinaus (`styles/components.css`), Nachbarn halten
Abstand (Chips, die umbrechen: `gap-y-4`). `e2e/tippflaechen.spec.ts` misst es auf allen Seiten, die man am Handy bedient.

Rückfragen und Meldungen: `await bestaetigen({ titel, bestaetigen })` statt `confirm()`,
`toastState.addToast(text, art)` statt `alert()` oder eigener Meldungszeilen, Eingabefehler
am Feld. Browser-Dialoge sind gesperrt (Ratsche). Pflichtfelder bekommen `required` (Formate
`pattern`, eigene Regeln das Feld-Attribut `regel`), das Formular `novalidate` und
`wennVollstaendig` (`utils/feldpruefung.svelte.ts`): Dann meldet jedes Feld selbst, alle auf
einmal, ohne Sprechblase des Browsers. Ein angefangenes Formular schützt
`vorDemVerlassenFragen` (`utils/verlassen.ts`); wohin ein Link aus einer Mail führt, hebt
`ansteuern` hervor (`utils/ansteuern.ts`).

## 3. Ratschen

Regeln, die ein Test festhält. Seit dem 24.12.2026 gibt es keine Altlasten mehr: Jede Regel gilt
für jede Datei, die Listen mit Ausnahmen („Bestand“) sind leer und bleiben es. Ist eine Ratsche rot,
wird aufgeteilt oder behoben, nicht eingetragen.

| Regel       | Frontend | Backend |
| ----------- | -------- | ------- |
| Dateigröße  | `src/lib/frontend-hygiene-dateigroesse.test.ts` | `internal/qualitaet/dateigroesse_ratsche_test.go` |
| Komplexität | ESLint `sonarjs/cognitive-complexity` | `internal/qualitaet/komplexitaet_ratsche_test.go` (`gocognit`) |
| Farben      | `src/lib/frontend-hygiene-farben.test.ts` (null erlaubt) | – |
| Browser-Dialoge | `src/lib/frontend-hygiene-browserdialoge.test.ts` (null erlaubt) | – |
| Begriffe    | `src/lib/frontend-hygiene-begriffe.test.ts` (die alten Wörter aus „Begriffe“ in `docs/OFFEN.md`; null erlaubt) | – |
| Symbole     | `src/lib/frontend-hygiene-icons.test.ts` (keine Emoji, keine handgezeichneten Symbole; null erlaubt) | – |
| Produktion  | – | `internal/qualitaet/produktion_test.go` (nur `util/env.go` vergleicht mit „production“) |
| Toter Code  | `src/lib/frontend-hygiene-erreichbar.test.ts` (jede Datei von einer Seite aus erreichbar, jede eigene CSS-Klasse benutzt; null erlaubt) | Gate `deadcode-gate.sh` (Abschnitt 4) |

## 4. Gates

Prüfungen mit einem Werkzeug, je ein Skript unter `scripts/`, das Hooks und CI gleich aufrufen.
Was Go-Code liest, rechnet dabei auch auf dem Mac für Linux: Sonst scheitert in der CI, was hier
grün war.

| Gate | Skript | Rot bei |
| ---- | ------ | ------- |
| Formatierung | `gofmt-gate.sh` | Go-Datei nicht mit gofmt formatiert |
| Toter Code | `deadcode-gate.sh` | Go-Funktion, die nur noch Tests oder niemand aufruft (Testattrappen `mock_*.go` ausgenommen) |
| Schwachstellen Go | `govulncheck-gate.sh` | erreichbare Lücke in einem Modul oder der Go-Fassung |
| Sicherheitsanalyse | `gosec-gate.sh` | Fund, der nicht in `gosec-bestand.txt` steht (dort nur zwei bewusste Ausnahmen mit Begründung) |
| Schwachstellen Frontend | `npm-audit-gate.sh` | Lücke HIGH oder CRITICAL in einer Abhängigkeit, die im Browser landet |
| Wächter | `waechter-test.sh` | `waechter.sh` (läuft auf dem Server alle fünf Minuten) handelt in einem der gespielten Fälle falsch |
| End-to-End | `e2e.sh` | ein Ablauf in `frontend/e2e/` scheitert (Playwright gegen gebautes Frontend, Backend und eine Wegwerf-Datenbank) |

Die Go-Fassung steht an zwei Stellen: `toolchain` in `backend/go.mod` (CI liest sie von dort),
`golang:<fassung>-alpine` im `Dockerfile`. Beim Anheben beide ändern.

## 5. Vor jedem Commit

Einmal je Arbeitsplatz `./scripts/install-hooks.sh`. Danach prüft Git selbst:

- **pre-commit** (rund zehn Sekunden): gofmt, ESLint, svelte-check.
- **pre-push** (gut zwei Minuten, alles zugleich): `go vet`, Go-Tests (`scripts/go-test.sh`), Vitest und alle
  Gates, wie die CI. Store-Tests und End-to-End-Tests laufen gegen Wegwerf-Datenbanken, sobald
  ein lokales Postgres erreichbar ist; in der CI immer.

Store-Tests holen sich ihre Datenbank mit `NewTestStore(t)`: eine eigene, migrierte
Wegwerf-Datenbank je Test. Neue SQL-Abfragen bekommen dort einen Test gegen die echte
Datenbank, keinen, der nur den SQL-Text nachprüft.

End-to-End-Tests (`pnpm test:e2e` oder `./scripts/e2e.sh e2e/<datei>.spec.ts`) legen ihre Daten
selbst an, mit Namen aus `einmalig()` (`frontend/e2e/hilfen.ts`), und finden Elemente über Rolle
und Beschriftung wie ein Screenreader. Fehlt einem Element die Beschriftung, bekommt es eine
(`aria-label`), statt dass der Test CSS-Klassen oder Positionen abzählt. Wer Einsatzwünsche
eintragen soll, muss im Kollegium stehen: `kollegium()` in den Hilfen trägt ihn ein.

Von Hand dasselbe:

```bash
cd frontend && pnpm check && pnpm lint && pnpm test -- run
cd backend  && go vet ./... && ../scripts/go-test.sh
```

Eine Änderung an der Oberfläche wird zusätzlich im Browser geprüft.
