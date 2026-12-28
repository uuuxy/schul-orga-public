# Sicherheitsmodell

> **Version:** 1.4
> **Stand:** Dezember 2026

Dieses Dokument beschreibt das Sicherheitsmodell der Schul-Orga Anwendung.

---

## 1. Rollenmodell

### 1.1 Definierte Rollen

> **Hinweis zur Datensicherheit:** Seit Version 5.1.1 werden alle sensitiven
> Tokens (Approval, Tracking) ausschließlich als **SHA256-Hash** in der
> Datenbank gespeichert. Es existieren keine Klartext-Backups in der DB.

| Rolle | Beschreibung | Vergabe |
| ------- | -------------- | --------- |
| `admin` | Vollzugriff auf alle Funktionen | Env-Variable `ADMIN_EMAILS` |
| `staff` | Zugriff auf Dashboard, Anträge bearbeiten | Manuell via Admin-UI |
| `teacher` | Kann Anträge erstellen, eigene verfolgen | Eintrag unter Einstellungen → Lehrkräfte |

### 1.2 Rollenmatrix (Wer darf was?)

| Aktion | `admin` | `staff` | `teacher` | Unauthentifiziert |
| -------- | :-------: | :-------: | :---------: | :-----------------: |
| Dashboard anzeigen | ✅ | ✅ | ❌ | ❌ |
| Antrag erstellen | ✅ | ✅ | ✅ | ❌ |
| Antrag genehmigen | ✅ | ✅ | ❌ | ❌ |
| Antrag ablehnen | ✅ | ✅ | ❌ | ❌ |
| Benutzer verwalten | ✅ | ❌ | ❌ | ❌ |
| Abteilungen verwalten | ✅ | ❌ | ❌ | ❌ |
| Kategorien verwalten | ✅ | ❌ | ❌ | ❌ |
| Termine nach Zweig | ✅ | ✅ | ✅* | ❌ |
| Eigene Anträge verfolgen | ✅ | ✅ | ✅ | ❌ |

> *Nur Zweigleitung und Vertretung (Einstellungen → Abteilungen) und nur die
> eigenen Zweige, mit dem eigenen Schulkonto („Mein Zweig“). Der Server schickt
> nur die Angaben zum Termin, keine Notizen, Adressen oder Antworten.

---

## 2. Authentifizierung

### 2.1 Login-Methoden

| Methode | Zielgruppe | Mechanismus |
| --------- | ------------ | ------------- |
| IMAP-Login | Alle Benutzer | E-Mail + Passwort gegen Schul-IMAP-Server |
| Admin-Login | Nur Admins | Via IMAP (Rolle via `ADMIN_EMAILS`) |

Ein Postfach der Schule allein genügt nicht, das haben vielleicht auch
Schülerinnen und Schüler. Stimmt das Passwort, muss die Adresse im Kollegium
stehen, für eine Abteilung oder Stelle antworten (auch in Vertretung) oder die
Rolle `admin` oder `staff` haben (`Store.HatZugang`). Sonst antwortet der Server
mit 403 und beginnt keine Sitzung.

> [!CAUTION]
> **DISABLE_AUTH**: Die Anwendung verfügt über einen Entwicklungs-Schalter
> `DISABLE_AUTH`. Wenn dieser gesetzt ist, werden IMAP-Checks übersprungen und
> jeder Benutzer kann sich als beliebige E-Mail einloggen.
>
> **Produktions-Schutz**: Ab Version 5.1.0 verweigert der Server den Start,
> wenn `ENV=production` UND `DISABLE_AUTH=true` gesetzt sind.

### 2.2 Session-Management

```mermaid
sequenceDiagram
    Browser->>Backend: session=ABC, csrf_token=XYZ
    Backend->>Database: SHA256(ABC), SHA256(XYZ)
```

**Sicherheitsmerkmale:**

- Session-Token wird als SHA256-Hash in DB gespeichert
- CSRF-Token ist an Session gebunden
- Cookies: `HttpOnly`, `Secure`, `SameSite=Lax`
- Ablauf 24 Stunden nach der letzten Benutzung (`SESSION_TTL`): Ist die halbe
  Zeit um, beginnt sie von vorn (`auth_session.go`), solange die Person
  eingetragen ist

### 2.3 Validierung bei jedem Request

1. Session-Cookie prüfen
2. Session-Hash in DB nachschlagen
3. **Rolle aus DB neu laden** (verhindert Privilege Escalation)
4. CSRF-Token bei POST/PUT/DELETE validieren

### 2.4 Token-Lebenszyklen (Magic Links)

- **Approval & Tracking Tokens**: Diese E-Mail-basierten "Magic Links" sind
  standardmäßig **14 Tage** lang gültig (`APPROVAL_TOKEN_TTL`). Danach antwortet
  die Stelle mit ihrem Schulkonto unter „Meine Freigaben“, ohne Frist.
- **Session-Tokens**: Laufen 24 Stunden nach der letzten Benutzung ab.

---

## 3. Content Security Policy (CSP)

```text
default-src 'self';
script-src 'self' 'sha256-<PRÜFSUMME>';
style-src 'self' 'unsafe-inline';
font-src 'self';
img-src 'self' data: blob:;
connect-src 'self';
frame-ancestors 'none';
object-src 'none';
base-uri 'self';
form-action 'self'
```

Schriften und Symbole (Roboto, Material Symbols) liefert der eigene Server aus;
keine Seite fragt bei Google oder einem Symbol-Dienst an.

Das eine Skript, das in der Startseite selbst steht (SvelteKit startet damit die
Oberfläche), ist über die Prüfsumme seines Inhalts freigegeben. Eingeschleuster
Text läuft damit nie.

---

## 4. Rate Limiting

| Was | gezählt je | Grenze | Zeitfenster | Variable |
| --- | ---------- | ------ | ----------- | -------- |
| Anmeldung | Konto und Internetadresse | 15 | 1 Minute | `LOGIN_RATE_LIMIT` |
| Falsche Passwörter, alle Konten | Internetadresse | 60 | 1 Minute | das Vierfache davon |
| Antrag stellen, Datei hochladen | Person | 200 | 1 Stunde | `TASK_CREATE_RATE_LIMIT` |
| Alles zusammen | Person | 1000 | 1 Minute | `API_RATE_LIMIT` |
| Alles ohne Anmeldung | Internetadresse | 10 000 | 1 Minute | das Zehnfache davon |

Aus der Schule kommen alle über dieselbe Internetadresse. Deshalb zählt je Person oder je Konto,
was sich so zählen lässt: Wer sich vertippt oder Passwörter durchprobiert, sperrt niemanden sonst
aus (`common.ZuViele`). Hinter dem Proxy (`TRUST_PROXY`) gilt der letzte Eintrag in
`X-Forwarded-For`, den er selbst anhängt; einen mitgebrachten Kopf glaubt der Server nicht.

Der Mailserver der Schule (Dovecot) hat eine eigene Bremse: Nach falschen Passwörtern lässt er jede
weitere Anmeldung von derselben Adresse bis zu 15 Sekunden warten, und für ihn kommen alle von diesem
Server. Damit ein Fremder so niemanden aussperrt, wartet die Anmeldung 20 Sekunden, und von einer
Internetadresse gehen höchstens 20 zugleich zum Mailserver, insgesamt höchstens 50
(`auth/anmeldebremse.go`, `schulkonto.HoechstensZugleich`).

Bei Überschreitung: `429` mit `Retry-After` und einem Satz, wie lange zu warten ist.

---

## 5. Datenzugriffspfade

### 5.1 Task-Daten

```mermaid
flowchart LR
    A[Benutzer] --> B{Authentifiziert?}
    B -->|Nein| C[401 Unauthorized]
    B -->|Ja| D{Rolle?}
    D -->|admin/staff| E[Alle Tasks sichtbar]
    D -->|teacher| F[Nur eigene Tasks]
    D -->|beteiligte Stelle| H[Tasks mit eigener Beteiligung]
    D -->|Zweigleitung| G[Schultermine des Zweigs, ohne Notizen und Adressen]
```

### 5.2 Admin-Funktionen

```text
/api/admin/* → AuthMiddleware → NurAdministration → Handler
```

### 5.3 Dashboard

```text
/api/tasks (auch das Archiv), Sammelaktionen → AuthMiddleware → NurSchulleitung → Handler
```

### 5.4 Ein einzelner Antrag

```text
/api/tasks/{id}/… → AuthMiddleware → CSRFProtection → Antragsrecht(Recht) → Handler
```

Was jemand an einem einzelnen Antrag darf, entscheidet eine Stelle:
`domain.RechteAmAntrag` (`backend/internal/domain/antragsrechte.go`), für Lehrkraft, beteiligte
Stelle und Schulleitung. Jede Route nennt ihr Recht (`cmd/server/routes_antrag.go`). Wer nicht
beteiligt ist, bekommt 404 wie bei einem unbekannten Antrag, wer beteiligt ist, aber nicht so,
403, was im Stand nicht geht, 409. Der Store prüft nur noch den Stand, nicht wer handelt; der
Test `cmd/server/routes_antrag_test.go` hält fest, dass jede Route unter `/api/tasks/{id}` durch
die Prüfung läuft. Der Link aus der Mail macht zur Stelle mit genau dieser Beteiligung
(`domain.RechteZumLink`).

### 5.5 Anhänge

```text
/api/tasks/{id}/anhaenge/{anhang}               → AuthMiddleware → Antragsrecht(sehen) → Datei
/api/tasks/approve/{token}/anhaenge/{anhang}    → Link aus der Mail → Datei
```

Ein Anhang gehört zu seinem Antrag und braucht dort das Recht „sehen“; eine Adresse für Dateien
ohne Antrag gibt es nicht. Hochgeladen wird mit zufälligem Namen, der Inhalt muss zur Endung
passen, ausgeliefert wird als Herunterladen mit dem ursprünglichen Namen (`uploads/anhang.go`).

---

## 6. Bekannte Einschränkungen

| Risiko | Status | Mitigierung |
| -------- | -------- | ------------- |
| IMAP-Passwort im Request | ⚠️ Akzeptiert | TLS-Verschlüsselung |
| Session in DB | ⚠️ Akzeptiert | Ausreichend für Nutzerzahl |
| Kein MFA | ⚠️ Akzeptiert | IMAP-Passwort als erster Faktor |
| Approval-Token in URL (SEC-05) | ⚠️ Akzeptiert (By Design) | HTTPS, 14 Tage gültig, SHA-256-Hash in DB, im Protokoll geschwärzt (`util.RedactPath`). Der Link gilt nach der Antwort weiter, bis er abläuft, damit die Stelle Verlauf und Ergebnis sieht; antworten geht nur bis zur Entscheidung. |
| CSRF-Cookie nicht `HttpOnly` (SEC-03) | ⚠️ Akzeptiert | Implementierung ist Synchronizer Token Pattern (DB-session-gebunden) + Double-Submit — stärker als reines Double Submit. XSS hebelt CSRF strukturell aus; primärer XSS-Schutz erfolgt über CSP-Header. Post-Go-Live: Migration zu `HttpOnly: true` via CSRF-Token aus Login-JSON-Body erfordert SSR-Architektur-Anpassung (`hooks.server.ts`). |

---

## 7. Was festgehalten wird

- **Verlauf am Antrag** (`task_ereignisse`): wer eingereicht, geändert, geantwortet, kommentiert und
  entschieden hat, mit Zeitpunkt. Alle Beteiligten sehen ihn.
- **Protokoll des Servers**: eine Zeile je Anfrage mit Pfad, Status und Dauer, dazu An- und
  Abmeldungen und Fehler. Adressen stehen dort gekürzt, Schlüssel aus Links und Inhalte gar nicht.
