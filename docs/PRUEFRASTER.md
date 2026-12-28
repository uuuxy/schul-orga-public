# Prüfraster

Dieses Raster ist die auf **schul-orga** übertragene Fassung des Prüf-Schemas,
das im Schwesterprojekt *Bibliothek* aus einem externen Datenbank-Prüfbericht
vom 13.08.2026 abstrahiert wurde. Es ist ein **nur lesender**
Durchgang über das ganze Programm; jeder Fund wird **am Code belegt**
(Datei:Zeile), Funde der Kategorie A zusätzlich am Live-Pfad bzw. gegen echtes
Postgres.

## Die lohnende Bauform

Die ergiebigste Fehlerklasse sind **Paare, die nur zufällig einig sind** — zwei
Listen, zwei Schreibweisen, zwei Wege zu demselben Zustand, die niemand
mechanisch zusammenhält. Kein Fehler, den jemand gemacht hat, sondern eine
Übereinstimmung, die niemand hält. Genau daraus entsteht bevorzugt ein **Gate**
(ein Test/eine Ratsche, die das Paar dauerhaft zusammenzwingt) — und das Gate
muss am alten Code **rot gesehen** worden sein, sonst beweist es nichts.

## Wann der Durchgang lohnt

Wenn sich die **Form** eines Schreibpfads ändert: neuer Endpunkt, neuer Rumpf,
andere Speicher-Granularität, neue Ausleitung. Bei reiner Kosmetik (z. B. eine
Sonar-Restliste) ist er Leerlauf.

## Die elf Fragen (für schul-orga konkretisiert)

1. **Konvention statt Regel** — Was hält nur per Verabredung zusammen, nicht
   mechanisch erzwungen? (`DisallowUnknownFields` gesetzt? Setzen alle
   Schreibwege denselben Spalten-Satz? Hängt Korrektheit an „das Frontend
   schickt schon das Richtige"?)
2. **Spezialwert / Doppeljob** — Wo bedeutet ein normal aussehender Wert (leer,
   `null`, `NaN`, `0`, ein Textwert) heimlich etwas — oder beim Ändern etwas
   anderes als beim Anlegen? (Leeres Zahlenfeld → Frist/Limit „aus"? Leerer
   Titel → Platzhalter?)
3. **Zwei Wahrheitsquellen** — Wo steht dieselbe Wahrheit an zwei Orten, die nur
   zufällig übereinstimmen? (Rollen-Vokabular
   `admin/teacher/staff` in DB/Go/Frontend; Menü-Sichtbarkeit vs.
   Routen-Schutz; genehmigungsberechtigte Rollen.)
4. **Wer sieht was** — Sichtbarkeit, PII, **Objektbindung (IDOR)**. Kann eine
   schwache Rolle über eine ID/einen Token an fremde Anträge, Uploads, Personen?
   Magic-Link- und Tracking-Token-Zugriff, `/uploads/`-Serve, „Mein Zweig“.
5. **Stille Fehler** — Wo meldet eine Operation Erfolg **ohne Wirkung** oder
   schluckt einen Fehler? (`RowsAffected` vs. Eingabelänge; 200 auf leeren
   Rumpf; errgroup-/ Hintergrund-Fehler, die nur geloggt oder gar verschluckt
   werden.)
6. **Zeit / Reihenfolge** — Zeitzonen (**ICS-Export**, Termine, Fristen im
   PDF/Mail), Token-Ablauf, Cron-Reihenfolge, Ticker/Timeouts, DST-Ränder. Nimmt
   etwas `time.Now()` in Container-Zeit (UTC) statt Schulzeitzone?
7. **Gate-Ehrlichkeit** — Tests/Gates, die sich still selbst überspringen (`if
   isVisible()`-Wächter, bedingte Skips ohne Begründung, Assertions hinter einer
   Sichtbarkeitsbedingung).
8. **Lebenszyklus** — Aufbewahrung und Löschpfade. Welche Tabelle/Datei mit
   personenbezogenem Bezug hat **keine Frist und keinen Löschweg**? (Anträge,
   Uploads, Tokens, Audit/Logs, Mail-Queue.)
9. **Ausleitung** — Wo verlässt eine **Kopie** der Daten die Anwendung: Datei,
   Mail, ICS-Export, Log, Fremdsystem (SMTP/IMAP)? Für jede Stelle: Wer darf
   lesen, wie lange lebt sie, ist sie verschlüsselt? *(Urteil, kein Gate.)*
10. **Rückweg** — Ist Backup/Restore begehbar und **am Ergebnis** bewiesen
    (nicht nur am Vorgang)? Liegt das Werkzeug dort, wo man es im Ernstfall
    braucht? (`update.sh`- Backup, `pg-backup`-Sidecar, Restore einer echten
    Datei.) *(Urteil, kein Gate.)*
11. **Geteilter Zustand** — Für jeden Bildschirm, der zentralen Zustand
    **liest**: Welcher Code lädt ihn auf diesem Pfad, was passiert im Fenster
    davor, was bei Fehlschlag — und hängt der Lader an einer Bedingung, die sein
    eigenes Ergebnis umlegt? *(Urteil, kein Gate.)*

## Einstufung

- **A** — kann still jemandem schaden (falsche Genehmigung, Datenverlust,
  PII-Leck, falsche Frist). Vor dem Echtbetrieb beheben.
- **B** — laut oder ohne Außenwirkung (bricht sichtbar, oder betrifft nur
  Betrieb/Doku).
- **C** — kosmetisch, nicht vor dem Pilotstart.

## Erledigung

Je Fund ein Commit. Wo eine „zufällig einige" Bauform dahintersteht: ein
mechanisches Gate, am alten Code rot gesehen. Sonst der kleinste Fix, der die
Klasse schließt.

---

## Durchgänge

Offene Funde stehen in `docs/OFFEN.md`, damit es nur einen Ort für Offenes gibt.
Die Durchgänge vom 16. August und vom 28. Dezember 2026 sind abgearbeitet, ihre
Funde stehen in `docs/ERLEDIGT.md`.
