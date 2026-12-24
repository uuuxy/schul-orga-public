# Changelog

<!-- markdownlint-disable MD024 MD013 -->

Geführt bis Mai 2026. Was seitdem kam, steht in `git log`, was daran entschieden wurde, in
[OFFEN.md](OFFEN.md).

## [5.5.0] - Go-Live Readiness & Security Hardening (2026-05-14)

### 🛡️ Sicherheit (Go-Live Audit)

- **SEC-01: Plaintext-Token-Fallback entfernt**: Die Unterstützung für unverschlüsselte
  Approval-Tokens wurde vollständig aus dem Backend entfernt. Alle Tokens werden
  nun zwingend als SHA-256 Hash validiert.
- **SEC-02: DISABLE_AUTH Hardening**: Die Umgebungsvariable `DISABLE_AUTH` wird
  in Produktionsumgebungen (`ENV=production`) nun strikt ignoriert, um versehentliche
  Sicherheitslücken zu verhindern.

### ⚡ Performance & Reaktivität

- **taskState.svelte.ts**: Umstellung auf `SvelteMap` für feinere Reaktivität
  beim Bulk-Update von Anträgen (Svelte 5 Runes).
- **Cleanup**: Datenbank-basiertes Rate-Limiting entfernt (Dead Code, ENG-01), da
  die In-Memory-Lösung für den aktuellen Betrieb performanter und ausreichend ist.

### 📖 Dokumentation

- **DSGVO**: `DSGVO_VERZEICHNIS.md` für den Echtbetrieb formatiert und aktualisiert.
- **Entwicklung**: `DEVELOPMENT.md` bereinigt und auf den neuesten Stand gebracht.
- **Cleanup**: `GO_LIVE_AUDIT_CHECKLISTE.md` nach erfolgreichem Abschluss aller
  kritischen Punkte entfernt.

## [5.2.1] - Security Hardening & Go Update (2026-05-12)

### 🔒 Sicherheit

- **Go 1.26.3**: Upgrade auf Go 1.26.3 behebt 10 CVEs in der Standardbibliothek
  (`net/http`, `crypto/tls`, `encoding/xml` u.a.).
- **Fehlerbehandlung**: Interne DB-/Store-Fehlermeldungen werden nicht mehr
  direkt an HTTP-Clients weitergegeben (`wunschzettel.go`). Rohe `err.Error()`-
  Rückgabe durch generische Meldung ersetzt; Details weiterhin in `slog`.
- **Dependency Audit**: `pnpm audit --prod` → 0 Vulnerabilities (Frontend).

### 📖 Dokumentation

- `ARCHITECTURE.md`, `DEPLOYMENT.md`: Go-Version auf 1.26.3 aktualisiert.
- `SECURITY_MODEL.md`: Aktuell (Stand Mai 2026).

### 🧹 Code-Qualität

- **RoleConfig**: 9 doppelte E-Mail-Felder aus `RoleConfig`-Struct entfernt;
  Single Source of Truth ist `EmailConfig`.
- **store.go**: Veralteten SQLite-Kommentar auf PostgreSQL korrigiert.
- **task_validation.go**: Doppelten Kommentar bereinigt.
- **HTTP-Konsistenz**: `bedarf_handler.go`, `rollover_handler.go`,
  `handler_admin_reset.go`, `handler_admin_reseed.go` — `http.Error()` und
  manuelle JSON-Strings durch einheitliche `common.RespondError/JSON()`-Helper
  ersetzt. Tote Method-Guards entfernt (chi handhabt 405 selbst).
- **handler_admin_reset_test.go**: Veralteten Test für entfernte Dead-Code-Guard
  gelöscht.

## [5.2.0] - Code-Qualität & Dokumentation (2026-02-18)

### 🔧 Refactoring

- **matrixState.svelte.ts**: Typen → `matrixTypes.ts`, Hilfsfunktionen → `matrixHelpers.ts` extrahiert (428 → 357 Zeilen).
- **taskState.svelte.ts**: SSE-Handling → `taskSseHandler.ts` ausgelagert (305 → 291 Zeilen).
- **useMagnetwand.svelte.ts**: Spalten-Builder → `magnetwandSpaltenBuilder.ts` extrahiert (272 → 184 Zeilen).
- **matrix_queries.go**: User-Queries → `user_queries.go` ausgelagert (306 → 210 Zeilen).
- **task_branch.go**: Auth-Logik → `branch_auth.go` extrahiert (263 → 105 Zeilen).
- **useLayoutLogic.svelte.ts**: Doppelter Import von `SvelteDate` bereinigt.
- **SettingsHub.svelte**: Version auf 5.2.0 korrigiert, SQLite → PostgreSQL.

### 📖 Dokumentation

- Deutsche Datei-Kopfkommentare für alle ~150 Backend-Go-Dateien hinzugefügt.
- Deutsche Datei-Kopfkommentare für alle ~240 Frontend-TS/Svelte-Dateien hinzugefügt.
- CHANGELOG.md, FRONTEND_ARCHITECTURE.md und README.md aktualisiert.

## [5.1.5] - UI Konsistenz & Icons (2026-02-17)

### 🎨 UI & UX

- **Kategorie-Icons**: Einheitliche Icons (Material Symbols Rounded) für Antrags-Kategorien eingeführt.
- **Frontend**: Neue `CategorySelect`-Komponente ersetzt das Standard-Dropdown im Antragsformular.
- **Dashboard**: Badges in der Aufgabenkarte zeigen nun ebenfalls das passende Icon zur Kategorie.
- **Assets**: `Material Symbols Rounded` Schriftart global eingebunden.
- **UI Polish:** Refactored "New Task" page layout to use Card UI with consistent theming (light/dark mode).
- **UI UX:** Added category icons to Dashboard (Filters, Calendar Events, Legend) and Branch Overview for better visual recognition.
- **Fix:** Resolved Dark Mode regression in CategorySelect styling.
- **Fix:** Replaced ligature-based icon rendering with `Icon` component to support kebab-case icon names (fixes broken icons in BranchTable and Dropdowns).
- **Fix:** Replaced hardcoded category colors in branch overview and filters with a fully dynamic system that uses the configured category colors from the database.
- **UI:** Centralized color contrast logic (`getTextColor`) to ensure optimal readability on all category colors.

## [5.1.4] - Lasttest-Infrastruktur & Konfigurierbarkeit (2026-02-17)

### ⚡ Performance & Lasttest

- **DB Connection Pool**: Von 25 auf **50** erhöht und konfigurierbar via `DB_MAX_OPEN_CONNS` / `DB_MAX_IDLE_CONNS`.
- **Rate Limits**: Konfigurierbar via `LOGIN_RATE_LIMIT`, `TASK_CREATE_RATE_LIMIT`, `API_RATE_LIMIT`.
- **k6 Lasttest**: Stresstest mit **50 gleichzeitigen Nutzern** (70 VUs gesamt) erfolgreich bestanden.
- **IMAP Mock-Modus**: `IMAP_HOST=mock` ermöglicht Lasttests ohne echten Mailserver.
- **SMTP Mock-Erkennung**: Health-Check und Mailer erkennen `mock` als gültigen Host.

### 🔧 Konfigurierbarkeit (docker-compose.yml)

- `ENV` via Umgebungsvariable steuerbar (Default: `production`).
- `DB_MAX_OPEN_CONNS` und `DB_MAX_IDLE_CONNS` als neue Env-Variablen.

## [5.1.3] - Theme, Deployment & Jules Fixes (2026-02-15)

### 🎨 Theme & UI

- **Button Visibility**: Fix für unsichtbare "Ablehnen" und "Genehmigen (Force)" Buttons. Einführung von `success`, `warning` und `danger` Tokens im neuen M3-Theme.
- **Input Styling**: Bereinigung redundanter CSS-Regeln in `app.css`.
- **Accessibility**: Automatische ARIA-Labels für Action-Buttons (via Jules/Palette) hinzugefügt.

### 🐳 Deployment & Ops

- **Docker Volumes**: Nutzung von `driver: local` für Volumes (`pg_data`, `app_uploads`, `app_archive`) zur vereinfachten Bereitstellung (Auto-Provisioning).
- **Build Fix**: Korrektur eines Syntax-Fehlers (klammerung) in `theme.css`.

### ⚡ Performance & Security (Jules)

- **SQL Optimierung**: `Batch Loading` für Genehmigungen und Anhänge nutzt nun effizientes `ANY($1)` (Bolt).

### 🛠️ Innovation & Maintenance (Jules Batch 2)

- **Test Suite**: Massive Erweiterung der Unit-Tests (Date-Parsing, Validation, Auth) für höhere Stabilität.
- **Performance**: Optimierter Kalender-Export (Bulk-Updates) und schnellerer Token-Abruf.
- **Fixes**: Behebung von PII-Leaks in IMAP-Logs und Body-Limit Middleware Tests.

### 🛡️ Security & Stability (Jules Batch 3)

- **Critical Fix**: Korrektur eines **Goroutine Leaks** bei abgebrochenen IMAP-Verbindungen (Resource Exhaustion Prevention).
- **Audit**: Neue Tests für `Audit Middleware` und erweitertes Tracing.
- **SSL**: Härtung der `IsSecure` Checks für Load-Balancer Umgebungen.

### 🚀 Performance & API (Jules Batch 4)

- **Search**: Implementierung von **Full Text Search (FTS)** für Aufgaben und Optimierung der Klassen-Regex-Filter.
- **Security**: Einführung von **Rate Limiting** für Login & Token Exchange APIs.
- **Cleanup**: Entfernung veralteter `Checkpoint`-Logik und Fix für Event-Target-Groups.

## [5.1.2] - Quality & Go 1.26 (2026-02-15)

### 🛡️ Security & Stability

- **Go 1.26**: Upgrade der Runtime und Build-Images auf Go 1.26.0.
- **Panic Recovery**: Zusätzlicher Schutz für Hintergrund-Jobs (`server_jobs.go`).
- **Validation Hardening**: Striktere Prüfung von Hex-Farben und Benutzer-Rollen.
- **Cookie Fix**: Kritischer Fix für Authentifizierungs-Cookies (Pfad korrigiert).

### ♻️ Refactoring

- **Backend Modularisierung**: Aufteilung der `settings.go` in wartbare Einzel-Handler.
- **Frontend Komponenten**: Extraktion von `ColorPicker.svelte` und Bereinigung von UI-Altlasten (`TaskRowActions`).

## [5.1.1] - Security Hardening Phase 2 (2026-02-13)

### 🛡️ Security Hardening

- **Branch Authentication**: Umstellung von langlebigen Cookies auf **Server-Side Sessions**. Branch-Tokens werden nun gegen eine temporäre Session eingetauscht (Redirect-Flow: Token -> 303 -> Session Cookie).
- **Network Isolation**: Docker-Ports (8080, 5432) sind nun strikt an **127.0.0.1** gebunden, um Zugriff von außen (außer via Reverse Proxy) zu verhindern.
- **Token Security**: Branch-Tokens, Approval-Links und Task-Tracking-Tokens werden nun als **SHA256-Hash** gespeichert und verarbeitet (Memory & Database).
- **Config Safety**: `DISABLE_AUTH` wird in Produktionsumgebungen (`ENV=production`) nun zwangsweise ignoriert.
- **Privacy Mode**: Tracking-Tokens für Anträge sind nicht mehr über die öffentliche API einsehbar (`json:"-"`).
- **Data Hygiene**: Klartext-Tokens (Approval/Tracking) werden nicht mehr in der Datenbank gespeichert (nur noch Hashes).
- **Vulnerability Fix**: Update auf Go 1.25.7 zur Behebung von `GO-2026-4337` (TLS Session Resumption).

## [5.1.0] - E2E Testing & CI Overhaul (2026-02-13)

### Hinzugefügt

- **Refactoring (ISP)**: Aufteilung des monolithischen `Repository`-Interfaces in fokussierte Interfaces (`TaskReader`, `TaskWriter`, `Approver`, etc.) für bessere Wartbarkeit.
- **E2E Tests**: Neue End-to-End Tests für Admin-Login, Branch-Genehmigungen und kompletten Task-Workflow (`frontend/e2e/`).
- **Testability**: `DISABLE_AUTH` Modus im Backend implementiert, um Tests ohne IMAP-Verbindung zu ermöglichen.
- **CI/CD Hardening**: Automatische Validierung der `Caddyfile`-Syntax und Markdown-Dokumentation (`markdownlint`) hinzugefügt.
- **Abhängigkeiten**: Minimale Go-Version auf 1.25 angehoben.

### Geändert

- **Dokumentation**: `ARCHITECTURE.md` und `DEVELOPMENT.md` aktualisiert, um die neuesten Änderungen widerzuspiegeln.
- **Doku-Linting**: Formatierungsfehler in `Anleitung_Antragstellung.md` behoben (Zeilenlängen, Code-Blöcke).

## [5.0.1] - Stability & Ops (2026-02-09)

### 🛡️ Stability

- **Rate Limit Fix**: Fixed a "serialization access" race condition in the
  rate limiter by switching to atomic database transactions (UPSERT).
- **Database**: Connection Pooling konfigurierbar via `DB_MAX_OPEN_CONNS` /
  `DB_MAX_IDLE_CONNS` (Default: 50).

### ⚙️ Operations

- **Deployment**: `deploy_hetzner.sh` now automatically creates a timestamped
  SQL dump backup of the database before stopping containers.
- **Backups**: Deployment script automatically rotates backups (keeps last 10).

### 🔒 Security Hardening

- **Rate Limit**: Changed to **Fail-Closed**. If the database is unreachable,
  the API now returns 503 instead of allowing the request, preventing bypass
  during DoS attacks.
- **Caddy**: Removed insecure `http://localhost` bypass to prevent Host-Header
  attacks.
- **Privacy**: E-Mail addresses in logs are now masked (`m***@example.com`)
  to improve GDPR compliance.

## [5.0.0] - Performance & Stability Release (2026-02-04)

### 🚀 Performance

- **Datenbank**: Index auf `archived_at` hinzugefügt, um "Full Table Scans"
  bei der Antragssuche zu eliminieren.
- **Frontend**: `skip_population` Optimierung eingeführt. Kalender-Ansichten
  laden nun keine schweren Anhänge/Genehmigungen mehr, was die Ladezeit
  drastisch reduziert (von Sekunden auf Millisekunden).
- **Cache**: `fileserver.go` erzwingt nun `Cache-Control: no-cache` für die
  App-Hülle, um sicherzustellen, dass Nutzer sofort die neue Version erhalten.

### 🐛 Bugfixes

- **Timeouts**: "Falsche" Timeouts behoben. Der Client ignoriert nun vom
  Nutzer abgebrochene Verbindungen (`AbortError`), statt sie als Fehler
  anzuzeigen.
- **Zweig-Kalender**: Farbdarstellung repariert. Die Kategorie-Metadaten
  werden nun auch in der Zweig-Übersicht korrekt geladen.

---

## [4.5.0] - Branch Overview & Security Hardening (2026-01-30)

### 🏛️ Branch Overview & Live Updates

- **Standardisierte Tokens**: Zugriff via `/branch/overview?token=[zweigname]`
  (z.B. `unterstufe`, `oberstufe`).
- **Sicherheits-Upgrade**: Doppelte Absicherung – der Zugriff erfordert nun
  zwingend einen **Schul-Login** PLUS das korrekte Token.
- **Improved UX**:
  - **Smart Redirect**: Falls nicht eingeloggt, leitet der "Zum Login"-Button
    nach erfolgreicher Anmeldung direkt zur geschützten Seite zurück.
  - **Live Updates**: Die Übersichtstabelle aktualisiert sich automatisch
    (SSE), sobald neue Anträge eingehen.

### 🛡️ Security Fixes

- **Login-Protection for SSE**: Live-Updates werden nun erst *nach*
  erfolgreichem Login aufgebaut, um serverseitige Rate-Limit-Sperren durch
  401-Loops zu verhindern.
- **HTML-Mails Restored**: Korrektur im Mailer-System; Status-Updates und
  Info-Mails werden wieder im korrekten HTML-Design versendet.

### 📚 Dokumentation

- **Cleanup**: `DEPLOYMENT.md` massiv gekürzt und auf den empfohlenen
  Docker-Weg fokussiert.
- **Update**: `README.md` um Branch-Overview-Features erweitert.

---

## [4.5.1] - Security Hardening (2026-01-30)

### 🛡️ Security

- **Session-Token Hashing**: Session- und CSRF-Tokens werden gehasht
  speichert (keine Klartext-Tokens in der DB).
- **HTTPS-Login Pflicht**: Login in Produktion verweigert, wenn keine
  HTTPS-Verbindung vorliegt.
- **Migration**: Bestehende Sessions werden bei Migration bereinigt.

---

## [4.0.4] - Infrastructure Hardening & Cleanups (2026-01-26)

### 🛡️ Security & Infrastructure

- **Strict CSP**: Implementierung einer strikten Content Security Policy (No
  `unsafe-inline`). Scripte und Styles werden nun via Nonce-Injection
  (`%sveltekit.nonce%`) im `fileserver.go` autorisiert.
- **CI/CD**: Migration der GitHub Actions auf **pnpm** (Caching-Fix) und
  Aktivierung strenger Linting-Regeln.
- **Backend**: Aufräumarbeiten im `middleware`-Code. `FileServer`-Logik wurde
  modularisiert (`fileserver.go`).

### 🐛 Bugfixes

- **Frontend Types**: Striktere TypeScript-Typisierung in `ApprovalRoleCard`,
  `TaskCardHeader` und `AdvancedFilterPopover` (Keine impliziten `any`s mehr).
- **Seed Data**: Initiale Abteilungs-ID für Realschule korrigiert
  (`realschule` statt `mittelstufe`).

### 📚 Dokumentation

- **Aktualisierung**: `ARCHITECTURE.md` und `HETZNER_GUIDE.md` auf den
  neuesten Stand gebracht.

---

## [4.0.3] - Refactoring & Modularization (2026-01-26)

### 🏗️ Backend Architecture

- **API Modularisierung**: Das monolithische `api` Paket wurde in fachliche
  Domänen aufgeteilt:
  - `internal/api/tasks`: Alle Aufgaben-Operationen.
  - `internal/api/approvals`: Genehmigungs-Workflows.
- **Handler Delegation**: Der `handler_core.go` delegiert nun sauber an
  Sub-Handler.

### 🎨 Frontend Cleanup

- **Konstanten Extraktion**: Hardcodierte Werte (Konferenzarten, Schulstufen)
  aus Komponenten (`PlanungMitteilungForm`, `DepartmentTable`) in zentrale
  `constants/`-Dateien verschoben.
- **Code Deduplication**: Redundante Logik entfernt.

### 🧹 Housekeeping

- **Dokumentation**: `ARCHITECTURE.md` und `SECURITY_AUDIT.md` aktualisiert.
- **Dev-Tools**: Veralteten `dozzle` Service aus `docker-compose.yml`
  entfernt.

## [4.0.2] - Professional Security Audit (2026-01-25)

### 🚨 Critical Security Fixes

- **XSS Prevention**: Implemented strict HTML sanitization in frontend
  (`sanitizeHtml`) for task details.
- **IMAP Hardening**: Enforced Perfect Forward Secrecy (PFS) and strong
  Cipher Suites (ECDHE) for mail server connections.
- **Privilege Escalation**: Middleware now re-validates user roles against
  the database on *every* request, preventing cached-role abuse.
- **IP Spoofing**: Rate Limiter now prefers trusted `X-Real-IP` header over
  spoofable `X-Forwarded-For`.
- **Public Status Page**: Fixed missing `rejection_reason` and `details`.
  Removed `approvals` list to protect internal workflow privacy.
- **Sanitization Persistence**: Fixed critical bug where sanitized JSON
  details were validated but not saved to DB. Now enforcing persistence of
  sanitized data.

## [4.0.1] - Security Hardening (2026-01-25)

### 🛡️ Security

- **CSP**: Removed `unsafe-inline` from Style-Src directive (Reduced XSS
  surface).
- **TLS**: Explicitly logging warnings for insecure SMTP configurations.
- **Secrets**: Removed default fallbacks for Database Passwords in Docker
  Compose.
- **PII Protection**: Removed email address storage from LocalStorage and
  Frontend Cookies. User identity is now strictly session-based.

### ♻️ Code Quality

- **Mailer Refactoring**: Introduced `MessageBuilder` to eliminate duplicated
  template logic between Mailer and Queue.
- **Cleanup**: Removed unused Interface Stubs (`NotifyApproval_Sync`).

## [4.0.0] - Enterprise & Staff Role (2026-01-24)

### 🏢 Enterprise Features

- **Database-First Config**: Migration von `.env`-basierten Konfigurationen
  (Abteilungen, E-Mails) hin zu einer vollständig datenbankgestützten
  Verwaltung.
- **Staff Role**: Neue Rolle "Mitarbeiter" (`staff`) eingeführt. Ermöglicht
  Zugriff auf das Dashboard (Antragsbearbeitung) ohne System-Admin-Rechte.
- **Admin UI**: Erweiterte Rollenverwaltung (`/admin`) zur Trennung von
  System-Admins und Mitarbeitern.

### 🧹 Cleanup

- **Env-Variablen**: Deprecated `EMAIL_*`, `ROLE_*`, und
  `BRANCH_MANAGER_EMAIL` Variablen entfernt. Die Datenbank ist nun die
  "Source of Truth".
- **Legacy Files**: Bereinigung alter Konfigurationsdateien.

---

## [3.8.0] - Codebase Refactoring & Wartbarkeit (2026-01-23)

### 🏗️ Backend Refactoring

- **task_queries.go → 4 Dateien**: Aufgeteilt in `task_crud.go`,
  `task_search.go`, `task_tokens.go`, `task_status.go` für bessere
  Wartbarkeit.
- **tasks.go**: Validierungs- und Benachrichtigungslogik in separate Dateien
  extrahiert (`task_validation.go`, `task_notifications.go`).
- **approval.go**: Business-Logik in `approval_rules.go` extrahiert (Wer
  genehmigt welche Klasse?).
- **upload.go**: Helper-Funktionen in `upload_utils.go` ausgelagert.

### 🎨 Frontend Refactoring

- **DigitalerAntrag.svelte**: Sub-Komponenten extrahiert (`FormHeader`,
  `ComplianceSection`, `CategoryForms`, `AttachmentsSection`).
- **TaskCard.svelte**: Info-Grid, Approval-Badges und Rejection-Banner als
  eigene Komponenten.
- **StatusFilterBar.svelte**: `AdvancedFilterPopover` als eigenständige
  Komponente.
- **DateiUpload.svelte**: `DropZone` und `FileUploadList` als
  wiederverwendbare Komponenten.
- **TaskApprovalsModal.svelte**: `ApprovalModalHeader` und `StatusMessages`
  extrahiert.
- **GlobalAttachmentWidget.svelte**: ❌ Gelöscht (Duplikat von DateiUpload).

### 🐳 Docker

- **docker-compose.prod.yml**: PostgreSQL-Service mit Healthcheck und
  `restart: always` hinzugefügt (Self-Healing).
- **Datenbank-Retry**: App wartet auf gesunde DB (`depends_on: db: condition: service_healthy`).

### ✨ Neue wiederverwendbare Komponenten

| Komponente | Pfad | Funktion |
| --- | --- | --- |
| `StatusMessages` | `common/StatusMessages.svelte` | Erfolgs-/Fehlermeldungen |
| `DropZone` | `upload/DropZone.svelte` | Drag & Drop Upload-Zone |
| `FileUploadList` | `upload/FileUploadList.svelte` | Dateiliste mit Entfernen-Button |
| `ApprovalModalHeader` | `dashboard/ApprovalModalHeader.svelte` | Modal-Header mit Task-Info |

---

## [3.7.0] - PostgreSQL Migration

### 🏗️ Datenbank-Wechsel

- **Core**: Vollständige Migration von **SQLite auf PostgreSQL**.
- **Performance**: Deutlich verbesserte Performance bei gleichzeitigen
  Schreibzugriffen und komplexen Abfragen.
- **Backup**: Umstellung auf professionelle PostgreSQL-Dump-Backups (via
  Sidecar-Container).
- **Cleanup**: Entfernung aller Legacy-SQLite-Artefakte und "Database Locked"
  Workarounds.

## [3.6.0] - Compliance & Secure Archiving

### 🛡️ 1001% Datensicherheit

- **Code-Level Retention Guard**: Der Server verhindert nun hart-codiert
  jegliche Löschung von Anträgen, die jünger als **365 Tage** sind.
- **JSON Insurance Policy**: Vor der Löschung aus der DB wird automatisch
  eine **JSON-Kopie** im Archiv-Ordner abgelegt.

### 🔍 Dashboard & Archiv

- **Integrierte Archiv-Suche**: Die Suchleiste filtert nun auch archivierte
  Anträge.
- **Performance**: Stressgetestet mit 5.000+ Einträgen und 80 gleichzeitigen
  Nutzern.

### 🔧 Konfiguration

- **Backup-Intervall**: Standard auf **stündlich** gesetzt.
- **Retention**: Standard-Aufbewahrung auf **366 Tage** erhöht.

---

## [3.5.5] - UI Unification & CSP Fix

### 🛡️ Sicherheit & Backend

- **CSP Fix**: Behoben: "No CSP nonce found in context". Middleware
  vereinheitlicht (`h.SecurityHeaders`), um Nonces korrekt für alle
  Ressourcen zu setzen.
- **Monitoring**: Dozzle Auth auf Datei-basiert (`users.yml`) umgestellt
  für stabilere Deployments.

### 🎨 UI & Workflow

- **Rollen-Vereinheitlichung**: "Zweigleitung" ist nun eine Standard-Rolle
  mit Checkbox und zentralem Senden-Button (kein separates Feld mehr).
- **Cleaner Layout**: Beschreibungen aus Rollen-Karten entfernt für kompaktes
  Design.
- **Info-Only Rollen**: "Presse" und "Kalender" erhalten nun reine
  Info-Mails ohne Genehmigungs-Link (Status "Informiert").
- **Lokalisierung**: Konsistente deutsche Bezeichnungen ("Presse" statt
  "press", etc.).

---

## [3.5.3] - Automatischer Kalender-Export

### ✨ Neue Funktionen

- **Automatischer Kalender-Export**: Wöchentlicher E-Mail-Versand (Montags
  07:00).
  - **Hybrid-Format**: Sendet jetzt `.ics` (Standard) UND `.csv` (LANIS) im
    Anhang.
  - **Delta-Modus**: Nur neu genehmigte Termine.
- **Monitoring**: Dozzle Log-Viewer Integration (Port 9999).

### 🛡️ Sicherheit (von 3.5.2)

- **Kritische Fixes**: Authentifizierung für `CreateTask` und Schutz vor
  E-Mail-Spoofing.
- **Verifizierung**: Automatisiertes Security-Skript zur dauerhaften
  Überwachung.

### 🛠 Verbesserungen

- **iCal**: Verbessertes Parsing von Start-/Endzeiten aus Task-Details.

---

## [3.5.4] - Production Architecture Hardening

### 🏗️ Architektur

- **Async Email**: Blockierende SMTP-Prüfung entfernt. Alle Emails laufen jetzt
  vollständig asynchron über die Mail-Queue.
- **SQLite Single-Writer**: Connection-Pool auf 1 reduziert. Eliminiert
  "database is locked" Fehler by Design.
- **Approval Fallback Chain**: 4-stufige Fallback-Kette garantiert, dass
  Genehmigungsanfragen immer einen Empfänger finden (Branch → Fallback →
  Admin).

### 🎨 UI

- **Approval Modal**: "An Zweigleitung weiterleiten"-Karte hat jetzt
  einheitliches Styling wie die anderen Genehmigungskarten.

### 🔧 Konfiguration

- **Neue Env-Variable**: `APPROVAL_FALLBACK_EMAIL` für zusätzliche
  Sicherheit im Genehmigungs-Routing.

---

## [3.5.0] (Latest)

### ✨ Funktionen

- **Backend Filter Support**: Vollständige Implementierung der Filter für
  Kategorie, Lehrerkürzel und Klasse im Backend.
- **Sorting Optimization**: Verbesserte Sortierlogik im Backend
  (Switch-Statement statt If-Else).
- **Advanced UI**: Neue Sortieroptionen (Datum auf-/absteigend, Eingang
  auf-/absteigend).

### 🐛 Fehlerbehebungen

- **Filtering**: Behoben: Backend ignorierte Filterparameter. Frontend-Logik
  (Refresh-Calls) und Backend-Query (SQL) korrigiert.
- **Erweiterte Filter**: Suchfeld wiederhergestellt und Dropdown-Kategorien
  repariert.
- **Datumsfilter**: SQLite `DATE()` Kompatibilität mit Go-Zeitstempeln
  gefixt.
- **UI-Korrekturen**:
  - Kategorie-Filter (`Veranstaltung`, `Ausflüge`) lassen sich nun per Klick
    deaktivieren (Toggle).
  - Button-Overflow in "Wartet auf Genehmigung"-Karten behoben (Buttons
    brechen nun um).
- **Aufräumen**: Entfernung von ungenutztem Legacy-Code (`sort`-Property)
  im Frontend-State.

---

## [3.0.0] - Major Release

### 🚀 E2E-Tests & Zuverlässigkeit

- **Automatisierung**: Vollständige End-to-End Testabdeckung (Playwright) für
  Login, Formulare und Dashboard.
- **Sicherheit**: "Zero Trust" Architektur mit zentralisiertem
  Cookie-Management und Public DTOs.
- **Benachrichtigung**: E-Mail-System und Genehmigungsworkflow verifiziert.

---

## [2.2.0]

### ⚡ Leistung (Serverseitige Paginierung)

- **Skalierbarkeit**: Dashboard lädt Anträge nun seitenweise (Pagination),
  optimiert für große Datensätze (>10.000 Einträge).
- **Backend**: Neue API-Struktur mit Metadaten und effizienten
  Datenbank-Abfragen.

---

## [2.0.0] - Architecture Rewrite

### 🏗️ Svelte 5 & Docker Native

- **Framework Upgrade**: Vollständige Migration auf Svelte 5 (Runes API).
  Entfernung aller Legacy-Stores.
- **Bereitstellung**: Einführung von Docker Multi-Stage Builds und
  `docker-compose` als Standard.
- **Design**: Migration auf Tailwind CSS 4 und Material Design 3.
- **Sicherheit**: IMAP-basierte Authentifizierung und atomare Transaktionen.

---

(Ältere Versionen wurden archiviert, um die Übersichtlichkeit zu wahren.)
