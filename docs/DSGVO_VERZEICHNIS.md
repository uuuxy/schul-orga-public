# Verzeichnis von Verarbeitungstätigkeiten (VVT)

## Schul-Orga – Digitales Antrags- und Planungssystem

**Verantwortlicher:** [Name und Ort der Schule eintragen]  
**Systemname:** Schul-Orga  
**Stand:** 24.12.2026  
**Technischer Kontakt:** [Name des Admins, E-Mail eintragen]  
**Datenschutzbeauftragter:** [Name + E-Mail eintragen — Pflichtangabe
nach Art. 30 Abs. 1 lit. a DSGVO]

---

## Inhaltsverzeichnis

1. [Zweck der Verarbeitung](#1-zweck-der-verarbeitung)  
2. [Betroffene Personen und Datenkategorien](#2-betroffene-personen-und-datenkategorien)  
3. [Freitextfelder – was wird eingetragen?](#3-freitextfelder--was-wird-eingetragen)  
4. [Löschfristen](#4-löschfristen)  
5. [Zugriff und Rollen](#5-zugriff-und-rollen)  
6. [Technische Schutzmaßnahmen](#6-technische-schutzmaßnahmen)  
7. [Auftragsverarbeitung / Dritte](#7-auftragsverarbeitung--dritte)  
8. [Rechte betroffener Personen](#8-rechte-betroffener-personen)

---

## 1. Zweck der Verarbeitung

| Funktion | Zweck | Rechtsgrundlage |
| --- | --- | --- |
| Anträge (Ausflüge, Veranstaltungen, Räume etc.) | Bearbeitung und Nachverfolgung schulischer Anträge | Art. 6 Abs. 1 lit. e DSGVO (öffentliche Aufgabe) |
| Einsatzwünsche (Unterrichtsverteilung) | Erfassung von Deputat und Unterrichtswünschen für die Verteilung im nächsten Schuljahr | Art. 6 Abs. 1 lit. e DSGVO |
| Kollegium (Name, Kürzel, E-Mail, Fächer) | Zuordnung der Anmeldung zum Kürzel, Unterrichtsverteilung | Art. 6 Abs. 1 lit. e DSGVO |
| Beteiligung von Stellen | Zustimmung oder Einwand zu einem Antrag, Verlauf der Entscheidung | Art. 6 Abs. 1 lit. e DSGVO |
| Authentifizierung (Sitzungen) | Zugriffsschutz | Art. 6 Abs. 1 lit. e DSGVO |

---

## 2. Betroffene Personen und Datenkategorien

### 2.1 Kollegium (Tabellen `users`, `teacher_qualifications`)

| Feld | Inhalt |
| --- | --- |
| `email` | Schul-E-Mail-Adresse, mit der sich die Lehrkraft anmeldet |
| `kuerzel` | Lehrerkürzel (z.B. „ABC“) |
| `first_name`, `last_name` | Vor- und Nachname |
| Fächer | Welche Fächer die Lehrkraft unterrichtet |
| `deleted_at` | Seit wann sie nicht mehr zum Kollegium gehört |

Eingetragen wird das Kollegium unter Einstellungen → Lehrkräfte, von Hand oder aus einer
Liste. Die Anmeldung trägt niemanden ein: Wer weder im Kollegium steht noch eine Rolle
oder Abteilung hat, wird trotz richtigem Passwort abgewiesen.

> Keine sensiblen Kategorien nach Art. 9 DSGVO (keine Gesundheits-,
> Religions- oder politischen Daten).

### 2.2 Schulleitung, Stellen und Rechte (Tabellen `user_roles`, `departments`)

| Wer | Gespeicherte Daten | Woher |
| --- | --- | --- |
| **Administration** | E-Mail-Adresse, Rolle `admin` | Konfiguration des Servers (`ADMIN_EMAILS`) oder Einstellungen → Rollen & Rechte |
| **Mitarbeit der Schulleitung** | E-Mail-Adresse, Rolle `staff` | Einstellungen → Rollen & Rechte |
| **Stellen** (Zweigleitungen, Hausmeister, Technik, Presse, Kalender-Verwaltung …) | E-Mail-Adresse der zuständigen Person und ihrer Vertretung | Einstellungen → Abteilungen |

### 2.3 Anträge (Tabellen `tasks`, `attachments`, `task_ereignisse`)

| Feld | Inhalt |
| --- | --- |
| `requestor_email`, `teacher_code` | E-Mail und Kürzel der Lehrkraft, die den Antrag gestellt hat |
| `title`, `class`, `due_date` | Titel, Klassen und Termin |
| `description`, `details` | Beschreibung und Angaben des Formulars, z.B. Begleitpersonen (→ Abschnitt 3) |
| `rejection_reason` | Grund einer Ablehnung (sichtbar für alle Beteiligten) |
| `internal_notes` | Interne Notizen (nur für die Schulleitung) |
| Anhänge | Datei und Dateiname, wer sie hochgeladen hat |
| Verlauf | Was wann geschah (eingereicht, angefragt, geantwortet, geändert, entschieden) und Kommentare, mit der Adresse der handelnden Person. Angezeigt wird statt der Adresse „Lehrkraft“, „Schulleitung“ oder die Stelle. |

### 2.4 Antworten der Stellen (Tabelle `task_approvals`)

Zu jedem Antrag, an dem eine Stelle beteiligt ist: Name der Stelle, E-Mail-Adresse der
Person und ihrer Vertretung, Zustimmung oder Einwand mit Begründung, Zeitpunkt. Die Einträge
gehören zum Antrag und werden mit ihm gelöscht.

### 2.5 Einsatzwünsche und Zuteilungen (Tabellen `einsatzwuensche`, `wishes`, `zuteilungen`)

| Feld | Inhalt |
| --- | --- |
| `user_id` | Die Lehrkraft (Verweis auf das Kollegium, keine kopierte Adresse) |
| `school_year` | Schuljahr (z.B. „26/27") |
| `deputat`, `reduzierung`, `grund` | Deputat, Reduzierung und Grund |
| Freitexte und Klassenleitung | Wünsche zum Einsatz (→ Abschnitt 3) |
| `abgegeben_am` | Wann die Lehrkraft abgegeben hat |
| Wünsche je Fach und Klasse | Stufe („Sehr gern“, „Gern“, „Wenn nötig“) |
| Zuteilungen je Fach und Klasse | Wer dort unterrichtet, für die Lehrkraft sichtbar, sobald die Planung veröffentlicht ist |

### 2.6 Ausgehende E-Mails (Tabelle `mail_queue`)

Empfänger, Betreff, Text und Stand des Versands. Die Mails enthalten Angaben des Antrags
(Titel, Klasse, Termin, Kürzel) und einen Link zu ihm. Einen Tag nach dem Versand wird der
Text geleert, danach bleiben nur Empfänger, Betreff und Zeitpunkt.

### 2.7 Sitzungen (Tabelle `sessions`)

E-Mail-Adresse, Hash des Sitzungsschlüssels (SHA-256), Ablaufzeit.

---

## 3. Freitextfelder – was wird eingetragen?

Diese Felder erlauben freie Texteingaben durch Nutzer. Hier steht, welche
Inhalte **zulässig und vorgesehen** sind:

### Anträge

| Feld | Vorgesehener Inhalt | Nicht einzutragen |
| --- | --- | --- |
| **Titel, Beschreibung und übrige Angaben** | Sachliche Angaben zum Vorhaben, Namen von Begleitpersonen und Mitwirkenden aus dem Kollegium | Namen von Schülerinnen, Schülern oder Eltern, Gesundheitsdaten |
| **Kommentar** | Rückfragen und Hinweise, für alle Beteiligten sichtbar | wie oben |
| **Begründung** (Einwand, Ablehnung) | Sachlicher Grund, für alle Beteiligten sichtbar | wie oben |
| **Interne Notizen** | Hinweise der Schulleitung, nur für sie sichtbar | Bewertungen von Personen |
| **Anhänge** | Pläne, Elternbriefe, Formulare zum Vorhaben | Listen mit Schülerdaten |

### Einsatzwünsche (Unterrichtsverteilung)

| Feld | Vorgesehener Inhalt |
| --- | --- |
| `grund` | Grund der Reduzierung (z.B. Teilzeit, Personalrat), keine Gesundheitsangaben |
| `klassenleitung` | Weiterführen, neu übernehmen oder keine |
| `ags` | Arbeitsgemeinschaften, die die Lehrkraft anbieten möchte |
| `stundenplan` | Wünsche zum Stundenplan (z.B. ein freier Tag) |
| `aufsichten` | Wünsche zu Aufsichten |
| `hinweis` | Hinweis an die Schulleitung, nur für sie sichtbar |

Die Texte wertet niemand automatisch aus, auch keine KI. Der Vorschlag für die Zuteilung
rechnet nur mit Fächern, Stufen und Stunden und läuft auf dem eigenen Server.

---

## 4. Löschfristen

| Datenkategorie | Frist | Mechanismus |
| --- | --- | --- |
| **Entfernte Lehrkräfte** | 12 Monate, nachdem sie aus dem Kollegium entfernt wurden | Täglich automatisch (`LoescheEntfernte`): Die Zeile und alles, was an ihr hängt (Fächer, Einsatzwünsche, Zuteilungen), wird gelöscht. Bis dahin holt ein neuer Eintrag mit derselben Adresse alles zurück. |
| **Einsatzwünsche und Planung** | Sobald ihr Schuljahr älter ist als das vorige | Täglich automatisch (`LoescheAltePlanung`): Klassen, Wünsche, Zuteilungen und Angaben dieses Schuljahres. |
| **Rechte und Stellen** | Bis jemand sie ändert | Beim Ausscheiden unter Einstellungen → Rollen & Rechte und → Abteilungen austragen. |
| **Archivierte Anträge** | Ein Jahr nach der Archivierung, nie früher (Einstellung `DELETE_ARCHIVED_DAYS`, mindestens 365) | Täglich automatisch (`AltesArchivLoeschen`), samt Anhängen, Verlauf und Antworten. Eine Kopie bleibt nur in den Sicherungen, bis auch sie ablaufen. |
| **Sitzungen** | 24 Stunden nach der letzten Benutzung | Stündlich automatisch (`CleanupSessions`) |
| **Ausgehende E-Mails** | Text einen Tag nach dem Versand, der Eintrag nach 30 Tagen, unzustellbare nach 90 Tagen | Automatisch (`MailsAufraeumen`) |
| **Anhänge ohne Antrag** (hochgeladen, aber nicht abgeschickt) | 24 Stunden | Täglich automatisch (`VerwaisteAnhaengeLoeschen`) |
| **Sicherungen der Datenbank** | 7 Tage, 4 Wochen und 6 Monate (je eine Sicherung) | Automatisch durch den Dienst `pg-backup` |

### Übersicht

```text
Lehrkraft scheidet aus
       │
       ▼
Aus dem Kollegium entfernt (deleted_at = jetzt): nirgends mehr zu sehen
       │
       ▼  (läuft täglich, unabhängig von Deploys)
       Nach 12 Monaten: endgültig gelöscht, samt Fächern,
       Einsatzwünschen und Zuteilungen
```

```text
Antrag gestellt → genehmigt / abgelehnt / zurückgezogen → archiviert
                                                              │
                                                              ▼  (täglich geprüft)
                                                  nach einem Jahr endgültig gelöscht,
                                                  samt Anhängen, Verlauf und Antworten
```

---

## 5. Zugriff und Rollen

| Rolle | Sieht | Sieht nicht |
| --- | --- | --- |
| **Administration** | Alle Anträge mit internen Notizen, Planung, Kollegium und Einstellungen | – |
| **Mitarbeit der Schulleitung** | Alle Anträge mit internen Notizen, Kalender | Planung, Einsatzwünsche, Einstellungen |
| **Lehrkraft** | Eigene Anträge mit Verlauf und Anhängen, eigene Einsatzwünsche, von anderen nur Kürzel und Stufe ihrer Wünsche je Klasse, eigener Unterricht, sobald die Planung veröffentlicht ist | Anträge anderer, interne Notizen, Adressen anderer |
| **Stelle** (Hausmeister, Technik, …) | Anträge, an denen sie beteiligt ist, mit Verlauf und Anhängen (über den Link aus der Mail oder angemeldet) | Einsatzwünsche, interne Notizen |
| **Zweigleitung und Vertretung** | Zusätzlich die Schultermine des eigenen Zweigs: Titel, Klassen, Datum, Stand, Kürzel und Begleitung | Notizen, Adressen und Antworten anderer Stellen |
| **Link aus der Bestätigungsmail** | Den eigenen Antrag und seinen Stand | Interne Notizen, Adressen, Verlauf |

Eine beteiligte Stelle bekommt per E-Mail einen Link, der 14 Tage gilt und nur diesen einen
Antrag öffnet. Gespeichert ist davon nur ein Hash.

---

## 6. Technische Schutzmaßnahmen

| Maßnahme | Details |
| --- | --- |
| **Verschlüsselung in Übertragung** | HTTPS via Caddy (TLS 1.2+) |
| **Schlüssel nur als Hash** | Sitzungen und Links aus Mails stehen als SHA-256-Hash in der Datenbank, nie im Klartext |
| **Rechte je Antrag** | Eine Stelle im Programm entscheidet, wer einen Antrag sieht und was er damit darf (`domain/antragsrechte.go`) |
| **Internetadressen im Log** | Das Protokoll kürzt sie |
| **Adressen im Log** | E-Mail-Adressen schwärzt der Server an einer Stelle (`util/logger.go`), Dateinamen von Anhängen schreibt er nicht |
| **Kein Logging von Anfrageinhalten** | Request-Bodies werden nicht geloggt |
| **Sicherungen** | Alle vier Stunden und vor jedem Update, nur für den Verwalter des Servers lesbar. Sie liegen auf demselben Server; eine Kopie an einem anderen Ort gehört verschlüsselt (`docs/BETRIEB.md`) |
| **Server** | Hetzner Cloud (Deutschland), ISO 27001 zertifiziert |

---

## 7. Auftragsverarbeitung / Dritte

| Dienstleister | Zweck | Rechtsgrundlage |
| --- | --- | --- |
| **Hetzner Online GmbH** | Serverhosting (Deutschland) | AVV vorhanden |
| **Mailserver der Schule** | Anmeldung mit dem Schulkonto (IMAP), Versand der Mails (SMTP) | Interne Infrastruktur, kein Dritter |

Es werden **keine** Daten an Google, Facebook, Analytics-Dienste oder sonstige
Drittanbieter übertragen, auch Schriften und Symbole liefert der eigene Server. Es gibt nur
zwei Cookies für die Anmeldung und ihren Schutz (technisch notwendig, kein Tracking).

---

## 8. Rechte betroffener Personen

Alle betroffenen Personen (Lehrkräfte, Funktionsträger) haben folgende Rechte
nach DSGVO:

| Recht | Artikel | Wie ausüben |
| --- | --- | --- |
| **Auskunft** – Welche Daten sind gespeichert? | Art. 15 | Schriftliche Anfrage an den Schuladministrator oder Datenschutzbeauftragten |
| **Berichtigung** – Falsche Daten korrigieren | Art. 16 | Anfrage an die Administration; Name, Kürzel und E-Mail stehen unter Einstellungen → Lehrkräfte |
| **Löschung** – „Recht auf Vergessenwerden" | Art. 17 | Anfrage an die Administration; aus dem Kollegium entfernt wird sofort, endgültig gelöscht nach 12 Monaten automatisch |
| **Einschränkung der Verarbeitung** | Art. 18 | Schriftliche Anfrage an Admin |
| **Widerspruch** | Art. 21 | Schriftliche Anfrage an Admin oder Datenschutzbeauftragten |
| **Beschwerde bei Aufsichtsbehörde** | Art. 77 | Hessischer Beauftragter für Datenschutz und Informationsfreiheit (HBDI), Wiesbaden |

> **Kontakt für Betroffenenanfragen:** [Admin-E-Mail eintragen]

---

*Dieses Dokument ist das Verzeichnis nach Art. 30 DSGVO und sollte bei*
*wesentlichen Änderungen am System aktualisiert werden.*
