// Datei: fehler.go – Fehler, die über Schichtgrenzen hinweg eine Bedeutung haben.
package domain

import "errors"

// ErrDuplicate meldet, dass ein Wert, der eindeutig sein muss, schon vergeben ist: der Name
// einer Kategorie, die E-Mail-Adresse einer Lehrkraft. Der Store erzeugt ihn aus der
// Postgres-Meldung unique_violation, die API antwortet darauf mit 409 statt mit 500
// (common.RespondSaveError).
var ErrDuplicate = errors.New("value already taken")

// ErrAdresseVergeben: Die neue Adresse einer Lehrkraft gehört schon einer anderen.
var ErrAdresseVergeben = errors.New("address already taken")

// ErrWithdrawn meldet einen Statuswechsel an einem zurückgezogenen Antrag. Die Lehrkraft hat ihn
// zurückgenommen; entscheiden oder wieder öffnen lässt er sich nicht mehr, die API antwortet 409.
var ErrWithdrawn = errors.New("request withdrawn by the teacher")

// ErrNotEditable meldet das Bearbeiten eines Antrags, über den schon entschieden ist oder der im
// Archiv liegt. Bearbeitet wird vor der Entscheidung; die API antwortet 409.
var ErrNotEditable = errors.New("request is decided or archived")

// ErrSchonEingereicht meldet, dass ein Antrag mit dieser Einreichung schon da ist: Das Formular hat
// ihn noch einmal geschickt, weil die Antwort nicht ankam. Er ist gespeichert, mit derselben Nummer.
var ErrSchonEingereicht = errors.New("request already submitted")

// ErrAnhangFehlt meldet einen Anhang, den es nicht mehr gibt (nach einem Tag ohne Antrag räumt der
// Server ihn weg), der schon zu einem anderen Antrag gehört oder den jemand anderes hochgeladen hat.
var ErrAnhangFehlt = errors.New("attachment not available")

// ErrUnveraendert meldet einen Statuswechsel, nach dem der Antrag schon so dasteht, etwa nach
// einem doppelten Klick. Es ist nichts zu tun: kein Eintrag im Verlauf, keine zweite Mail.
var ErrUnveraendert = errors.New("request already has this status")

// ErrInzwischenAnders meldet, dass etwas nicht mehr so dasteht, wie es jemand beim Ändern vor sich
// hatte: Jemand anderes war schneller. Dessen Stand bleibt, die API antwortet 409.
var ErrInzwischenAnders = errors.New("changed by someone else in the meantime")

// ErrFesteKategorie meldet, dass eine Antragsart ein eigenes Formular hat: Es hängt an ihrem Namen,
// deshalb lässt sie sich nicht umbenennen oder löschen.
var ErrFesteKategorie = errors.New("category has its own form")
