# Betrieb

Einrichten, aktualisieren, sichern, wiederherstellen. Alle Befehle laufen auf dem Server im
Ordner des Repositorys, als der Benutzer, dem die Installation gehört.

## 1. Was läuft

| Container | Aufgabe |
| --------- | ------- |
| `school-calendar-app` | die Anwendung: Go-Server mit dem gebauten Frontend, von außen nicht erreichbar |
| `school-calendar-db` | PostgreSQL 15, Daten im Volume `school-calendar-pgdata` |
| `schul-orga-pg-backup-1` | sichert die Datenbank alle vier Stunden nach `./backups` |

HTTPS macht ein eigener Caddy für alle Anwendungen des Servers. Er erreicht die Anwendung über
das Docker-Netz `caddy_global_net`. Anhänge liegen im Volume `school-calendar-uploads`.

## 2. Einrichten

Voraussetzungen: Docker mit Compose, eine Domain, die auf den Server zeigt, und ein Konto auf
dem Mailserver der Schule für den Versand.

```bash
git clone https://github.com/uuuxy/schul-orga-public.git schul-orga && cd schul-orga
cp .env.prod.example .env.prod && chmod 600 .env.prod   # dann ausfüllen
docker network create caddy_global_net                  # falls es noch fehlt
./update.sh
```

Das Zeichen der Schule auf der Anmeldeseite und in den Mails ist `frontend/static/logo-light.png`
(300 × 249 Pixel, weißer oder durchsichtiger Grund). Ein eigenes kommt vor `./update.sh` dorthin.

In die Caddyfile gehört dieser Block. Die langen Fristen braucht die Live-Verbindung, über die
Änderungen sofort bei allen ankommen:

```text
planer.ihre-schule.de {
    reverse_proxy school-calendar-app:8080 {
        transport http {
            response_header_timeout 300s
            read_timeout 600s
            write_timeout 600s
        }
    }
    header Strict-Transport-Security "max-age=31536000; includeSubDomains"
}
```

Danach meldet sich eine Adresse aus `ADMIN_EMAILS` mit ihrem Schulkonto an und legt unter
Einstellungen das Kollegium (Datei importieren), die Stellen und die Kategorien an. Klassen und
Schuljahr stehen unter Planung → Vorbereiten.

## 3. Aktualisieren

```bash
./update.sh
```

Das Skript sichert die Datenbank, holt den neuen Stand, baut, startet und prüft, ob wirklich der
neue Stand läuft. Offene Browserfenster bemerken das Update selbst und bieten an, neu zu laden.
Scheitert etwas, nennt das Skript die Befehle für den Weg zurück.

Wer eine Einstellung in `.env.prod` ändert, startet danach neu:

```bash
docker compose --env-file .env.prod -f docker-compose.prod.yml up -d
```

## 4. Sichern

| Was | Wo | Wie lange |
| --- | -- | --------- |
| Datenbank, alle vier Stunden | `backups/last`, `daily`, `weekly`, `monthly` | 7 Tage, 4 Wochen, 6 Monate |
| Datenbank, vor jedem Update | `backups/backup_….sql.gz` | 30 Tage |

Die Sicherungen liegen auf demselben Server. Sie helfen, wenn jemand etwas löscht oder ein Update
schiefgeht. **Geht der Server verloren, sind sie mit weg.** Die Anhänge sind in keiner Sicherung.
Beides gehört deshalb regelmäßig an einen anderen Ort, und dort verschlüsselt, denn es sind
persönliche Daten. Vom eigenen Rechner aus:

```bash
ssh root@SERVER 'cat /root/schul-orga/backups/last/schulplaner_db-latest.sql.gz' \
  | gpg -c -o schulorga-datenbank-$(date +%F).sql.gz.gpg
ssh root@SERVER 'docker run --rm -v school-calendar-uploads:/u:ro alpine tar cz -C /u .' \
  | gpg -c -o schulorga-anhaenge-$(date +%F).tar.gz.gpg
```

## 5. Wiederherstellen

```bash
./scripts/wiederherstellen.sh                                  # welche Sicherungen gibt es?
./scripts/wiederherstellen.sh backups/daily/schulplaner_db-….sql.gz
```

Das Skript prüft die Datei, fragt nach, sichert den jetzigen Stand und tauscht die Datenbank erst
aus, wenn die Sicherung vollständig eingespielt ist. Eine ältere Sicherung passt der Server beim
Start selbst an die neue Fassung an.

**Auf einem neuen Server:** einrichten wie in Abschnitt 2, die entschlüsselte Sicherung nach
`backups/` legen und einspielen. Dann die Anhänge:

```bash
gpg -d schulorga-anhaenge-….tar.gz.gpg \
  | docker run --rm -i -v school-calendar-uploads:/u alpine sh -c 'tar xz -C /u && chown -R 10001:10001 /u'
```

Ein- bis zweimal im Jahr lohnt eine Probe: Sicherung holen, auf einem anderen Rechner mit Docker
einspielen, anmelden, einen Antrag öffnen.

## 6. Passwörter ändern

- **Datenbank:** `docker exec -it school-calendar-db psql -U planer_user -d schulplaner_db`, dort
  `\password` eingeben und das neue Passwort zweimal. Danach `DB_PASSWORD` in `.env.prod` ändern und
  neu starten (Abschnitt 3). Nur die Datei zu ändern genügt nicht: Die Datenbank kennt das neue
  Passwort dann nicht, und die Anwendung startet nicht.
- **Versandkonto:** `SMTP_PASS` in `.env.prod` ändern und neu starten.
- **Anmelden:** Das prüft der Mailserver der Schule. Gespeichert ist hier kein Passwort.

## 7. Wenn etwas nicht geht

Zuerst ins Protokoll sehen: `docker logs --tail 100 school-calendar-app`. Fehler stehen dort mit
`"level":"ERROR"`.

| Was | Woran es meistens liegt |
| --- | ----------------------- |
| Seite nicht erreichbar | `docker ps`: Laufen alle drei Container? Antwortet `docker exec school-calendar-app wget -qO- http://127.0.0.1:8080/api/health`, liegt es an Caddy oder an der Domain. |
| „Die Datenbank antwortet nicht“ | `docker logs --tail 50 school-calendar-db`. Nach geändertem Passwort: Abschnitt 6. |
| Niemand kann sich anmelden | `IMAP_HOST`, `IMAP_PORT` und `MAIL_DOMAIN` in `.env.prod`; der Mailserver muss vom Server aus erreichbar sein. |
| Eine Person kann sich nicht anmelden | Name oder Passwort des Schulkontos. Nach 15 Versuchen in einer Minute hilft eine Minute Warten. |
| „… noch nicht eingetragen“ bei der Anmeldung | Einstellungen → Lehrkräfte: die Person mit ihrer Schuladresse eintragen. Auch eine Rolle oder eine Abteilung genügt. |
| Angemeldet, aber „Planung“ und „Einstellungen“ fehlen | Beides ist der Administration vorbehalten: Einstellungen → Rollen oder `ADMIN_EMAILS`. |
| Jemand fehlt in der Planung oder hat kein Kürzel | Einstellungen → Lehrkräfte. Nur wer dort steht, gehört zum Kollegium. |
| Mails kommen nicht an | Das Protokoll nennt den Grund. Der Server versucht es mehr als einen Tag lang weiter. |
| Links in Mails führen ins Leere | `APP_URL` in `.env.prod` ist nicht die Adresse, unter der alle Schul-Orga öffnen. |
| Festplatte voll | `docker system df`. `./update.sh` räumt den alten Build-Cache auf; niemals `docker volume prune`, dort liegen die Daten. |
