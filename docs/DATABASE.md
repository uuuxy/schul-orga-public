# Datenbank

PostgreSQL 15. Das Schema entsteht allein aus den Migrationen in
`backend/internal/store/migrations_pg/`; der Server wendet sie beim Start an. Wie man eine neue
schreibt, steht in [DEVELOPMENT.md](DEVELOPMENT.md), Sichern und Wiederherstellen in
[BETRIEB.md](BETRIEB.md).

## Anträge

| Tabelle | Inhalt |
| ------- | ------ |
| `tasks` | Ein Antrag. `status` ist `Open`, `PendingApproval`, `Approved` oder `Rejected`, `details` die Angaben des Formulars als JSON, `due_date` der Termin. `archived_at` legt ihn ins Archiv. `einreichung` verhindert, dass dasselbe Formular zweimal ankommt. |
| `task_approvals` | Eine beteiligte Stelle mit ihrer Antwort, jede an einem Antrag höchstens einmal. Zu jeder Person gehört ein eigener Link, gespeichert als Hash (`token_hash`), gültig bis `expires_at`. |
| `task_ereignisse` | Der Verlauf: eingereicht, geändert, geantwortet, kommentiert, entschieden. |
| `attachments` | Anhänge. Die Datei liegt im Ordner `UPLOAD_DIR` unter einem zufälligen Namen; ohne `task_id` gehört sie noch zu keinem Antrag und verschwindet nach einem Tag. |
| `categories` | Die Antragsarten. Der Name verbindet sie mit ihrem Formular; `schultermin` sagt, ob ein genehmigter Antrag in den Kalender kommt. |
| `departments` | Die Stellen: Zweigleitungen (`art = 'zweig'`), Hausmeister, Technik und andere, mit Person und Vertretung. |
| `kategorie_stellen` | Welche Stellen bei welcher Antragsart immer beteiligt sind. |

## Menschen

| Tabelle | Inhalt |
| ------- | ------ |
| `users` | Das Kollegium mit Kürzel. `deleted_at` heißt entfernt; nach zwölf Monaten löscht der Server die Zeile endgültig. |
| `user_roles` | Wer mehr darf als eine Lehrkraft. Administration sind auch die Adressen aus `ADMIN_EMAILS`. |
| `sessions` | Angemeldete, der Schlüssel als Hash. Läuft 24 Stunden nach der letzten Benutzung ab. |

## Planung

| Tabelle | Inhalt |
| ------- | ------ |
| `planning_settings` | Das Schuljahr der Abfrage, ob sie läuft und bis wann. |
| `school_years` | Welche Schuljahre veröffentlicht sind. |
| `classes` | Die Klassen je Schuljahr mit Jahrgang und Schulform. In der Oberstufe sind es die Spalten der Matrix, etwa 12GK3. |
| `kurse` | Die Kurse der Oberstufe: ein Fach in einer Spalte, mit seinen Wochenstunden. |
| `subjects`, `curriculum_hours` | Die Fächer und die Stundentafel der Klassen: Wochenstunden je Jahrgang und Zweig. Sie gelten ab `ab_schuljahr`, bis eine neuere kommt; leer ist die Vorgabe. |
| `teacher_qualifications` | Welche Fächer eine Lehrkraft unterrichtet. |
| `einsatzwuensche` | Deputat, Reduzierung und Wünsche zum Stundenplan je Lehrkraft und Schuljahr. |
| `wishes` | Ein Wunsch: ein Fach in einer Klasse, mit Priorität 1 bis 3. |
| `zuteilungen` | Wer welche Klasse in welchem Fach unterrichtet; `herkunft` sagt, ob von Hand oder aus dem Vorschlag. |

## Im Hintergrund

| Tabelle | Inhalt |
| ------- | ------ |
| `mail_queue` | Mails, die hinaus sollen. Der Inhalt verschickter Mails wird nach einem Tag geleert. |
| `offene_meldungen` | Ereignisse, über die noch niemand benachrichtigt wurde. |
| `goose_db_version` | Welche Migrationen gelaufen sind. |
