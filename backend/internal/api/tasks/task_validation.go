// task_validation.go – Was ein Antrag mitbringen muss, beim Einreichen wie beim Ändern. Das Formular
// prüft dasselbe vorher am Feld; hier steht es für alles, was daran vorbeikommt.
package tasks

import (
	"errors"
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf8"

	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"

	"github.com/microcosm-cc/bluemonday"
)

// Wie lang die Eingaben höchstens sein dürfen, in Zeichen (constants/validation.ts im Frontend).
const (
	maxTitel        = 500
	maxBeschreibung = 2000
	maxKlasse       = 100
)

// besuchVorlauf: So viele Unterrichtstage vorher muss ein Unterrichtsbesuch angemeldet sein.
const besuchVorlauf = 3

// angabenPruefen bereinigt und prüft einen Antrag: Pflichtangaben, dann die Regeln seiner Art, dann
// die Angaben des Formulars. bisher ist der Termin vor einer Änderung, beim Einreichen nil: Den
// Vorlauf braucht nur ein neuer Termin, sonst ließe sich kurz vorher nicht einmal der Raum ändern.
func angabenPruefen(t *domain.Task, bisher *time.Time) error {
	bereinigen(t)
	if err := pflichtangabenPruefen(t); err != nil {
		return err
	}
	if err := bestaetigungenPruefen(t); err != nil {
		return err
	}
	if t.Category == domain.ArtUnterrichtsbesuch && tag(t.DueDate) != tag(bisher) {
		if err := vorlaufPruefen(*t.DueDate, time.Now()); err != nil {
			return err
		}
	}
	return detailsPruefen(t)
}

// bereinigen macht aus den Textfeldern reinen Text und vereinheitlicht die Klassen.
func bereinigen(t *domain.Task) {
	t.Title = nurText(t.Title)
	t.Description = nurText(t.Description)
	t.Category = nurText(t.Category)
	t.Class = util.NormalizeClass(nurText(t.Class))
}

// ohneHTML kennt kein erlaubtes Element; Policies sind nach dem Anlegen nebenläufig nutzbar.
var ohneHTML = bluemonday.StrictPolicy()

// nurText entfernt HTML-Elemente (gegen XSS, falls eine Ausgabe je vergisst zu maskieren). Der Filter
// liefert HTML, also „Kunst &amp; Musik“; gespeichert wird Text, sonst stünde das so in der Liste.
func nurText(s string) string {
	return strings.TrimSpace(html.UnescapeString(ohneHTML.Sanitize(s)))
}

// pflichtangabenPruefen: Pflichtfelder und Längen, in der Reihenfolge des Formulars. Das Datum
// ist in jeder Antragsart Pflicht (Entscheidung vom 20.11.2026), auch beim Ändern. Eine Mitteilung
// an die Planung betrifft die Lehrkraft, keine Klasse.
func pflichtangabenPruefen(t *domain.Task) error {
	switch {
	case t.Title == "":
		return errors.New("Der Titel fehlt.")
	case utf8.RuneCountInString(t.Title) > maxTitel:
		return fmt.Errorf("Der Titel ist zu lang, höchstens %d Zeichen.", maxTitel)
	case utf8.RuneCountInString(t.Description) > maxBeschreibung:
		return fmt.Errorf("Die Beschreibung ist zu lang, höchstens %d Zeichen.", maxBeschreibung)
	case t.Class == "" && t.Category != domain.ArtMitteilung:
		return errors.New("Die Klasse fehlt.")
	case utf8.RuneCountInString(t.Class) > maxKlasse:
		return fmt.Errorf("Es sind zu viele Klassen, höchstens %d Zeichen.", maxKlasse)
	case t.DueDate == nil:
		return errors.New("Das Datum fehlt.")
	}
	return nil
}

// bestaetigungenPruefen: Die Tagesexkursion braucht beide Bestätigungen (Qualifikationen und
// Klassenarbeitsplan). Sie gehören zum Ausflug; die Veranstaltung fragt sie nicht ab.
func bestaetigungenPruefen(t *domain.Task) error {
	switch {
	case t.Category != domain.ArtTagesexkursion:
		return nil
	case !t.ScheduleMatched:
		return errors.New("Bitte bestätigen Sie, dass der Termin mit dem Klassenarbeitsplan abgeglichen ist.")
	case !t.ComplianceVerified:
		return errors.New("Bitte bestätigen Sie, dass die nötigen Qualifikationen vorhanden sind.")
	}
	return nil
}

// vorlaufPruefen: Ein Unterrichtsbesuch braucht drei Unterrichtstage (Montag bis Freitag) Vorlauf,
// wie das Formular es am Datum sagt (utils/ubValidation.ts).
func vorlaufPruefen(termin, jetzt time.Time) error {
	fruehestens := time.Date(jetzt.Year(), jetzt.Month(), jetzt.Day(), 0, 0, 0, 0, time.UTC)
	for fehlen := besuchVorlauf; fehlen > 0; {
		fruehestens = fruehestens.AddDate(0, 0, 1)
		if t := fruehestens.Weekday(); t != time.Saturday && t != time.Sunday {
			fehlen--
		}
	}
	if termin.UTC().Before(fruehestens) {
		return fmt.Errorf("Ein Unterrichtsbesuch braucht drei Unterrichtstage Vorlauf, frühestens geht der %s.", fruehestens.Format("02.01.2006"))
	}
	return nil
}
