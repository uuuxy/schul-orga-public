// hochladen.go – einen Anhang annehmen: prüfen, unter einem zufälligen Namen ablegen, eintragen.
package uploads

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
)

const (
	// Größe und Dauer wie in der Oberfläche (utils/upload.ts, api/client.ts).
	hoechstensBytes = 10 << 20
	hoechstensLange = 5 * time.Minute
	// Was die Anfrage neben der Datei mitbringt: Trennzeilen und Kopfzeilen des Formulars.
	umschlagBytes = 1 << 16
	// So viele Dateien ohne Antrag je Person. Das Formular nimmt fünf und lädt sie erst beim Absenden hoch;
	// ohne Grenze füllte ein einziges Konto die Platte, bevor nachts jemand aufräumt.
	hoechstensWartende = 50
)

// imBrowser: was der Browser selbst zeigt; alles andere lädt er herunter.
var imBrowser = []string{"image/jpeg", "image/png", "image/gif", "image/webp", "application/pdf", "text/plain"}

// erlaubt: Was eine Datei ist, sagt ihr Anfang, nicht ihr Name. Word, Excel und PowerPoint (docx,
// xlsx, pptx) sind dabei ZIP-Archive. Die alten Formate (doc, xls, ppt) lassen sich so nicht
// erkennen, sie bleiben draußen.
var erlaubt = append([]string{"application/zip"}, imBrowser...)

// UploadAttachment: POST /attachments/upload. Zu einem Antrag gehört der Anhang erst, wenn dieser
// gesendet ist; bis dahin räumt VerwaisteAnhaengeLoeschen ihn nach einem Tag wieder weg.
func (h *Handler) UploadAttachment(w http.ResponseWriter, r *http.Request) {
	if !h.nochPlatz(w, r) {
		return
	}
	datei, err := empfangen(w, r)
	if err != nil {
		nichtAngekommen(w, err)
		return
	}
	anfang := make([]byte, 512)
	n, err := io.ReadFull(datei, anfang)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		nichtAngekommen(w, err)
		return
	}
	typ := http.DetectContentType(anfang[:n])
	if medientyp, _, _ := mime.ParseMediaType(typ); !slices.Contains(erlaubt, medientyp) {
		slog.Warn("Anhang abgelehnt", "typ", typ)
		// Wer noch sendet, während die Antwort kommt, sieht einen Abbruch statt der Meldung.
		_, _ = io.Copy(io.Discard, r.Body)
		common.RespondError(w, http.StatusBadRequest, "Diese Datei geht nicht. Erlaubt sind PDF, Bilder, Text und Office-Dateien (docx, xlsx, pptx).")
		return
	}
	pfad, groesse, err := h.ablegen(io.MultiReader(bytes.NewReader(anfang[:n]), datei), filepath.Ext(datei.FileName()))
	if err != nil {
		nichtAngekommen(w, err)
		return
	}
	anhang := domain.Attachment{Filename: datei.FileName(), Path: pfad, FileType: typ, Von: auth.Adresse(r)}
	if anhang.ID, err = h.store.CreateAttachment(r.Context(), anhang); err != nil {
		h.loeschen(pfad)
		common.Gescheitert(w, err, nichtGespeichert)
		return
	}
	// Ohne den Dateinamen: Darin stehen auch mal Namen von Schülerinnen und Schülern.
	slog.Info("Anhang hochgeladen", "attachment_id", anhang.ID, "bytes", groesse, "typ", typ)
	common.RespondJSON(w, http.StatusCreated, anhang)
}

// nochPlatz antwortet selbst, wenn schon zu viele Dateien der Person auf einen Antrag warten.
func (h *Handler) nochPlatz(w http.ResponseWriter, r *http.Request) bool {
	n, err := h.store.WartendeAnhaenge(r.Context(), auth.Adresse(r))
	if err != nil {
		common.Gescheitert(w, err, nichtGespeichert)
		return false
	}
	if n >= hoechstensWartende {
		common.RespondError(w, http.StatusTooManyRequests, "Von Ihnen warten schon 50 Dateien auf einen Antrag. Senden Sie erst einen ab; was übrig bleibt, ist morgen weg.")
		return false
	}
	return true
}

// empfangen öffnet die Datei im Formular (Feld „file“). Gelesen wird sie nach und nach und geht gleich
// auf die Platte: Lägen hundert Fotos zugleich ganz im Speicher, reichte er nicht.
func empfangen(w http.ResponseWriter, r *http.Request) (*multipart.Part, error) {
	// Über das Handynetz brauchen 10 MB länger als die 20 Sekunden, die der Server sonst wartet. Kann
	// er die Frist nicht verlängern, bleibt es bei ihnen.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(hoechstensLange))
	r.Body = http.MaxBytesReader(w, r.Body, hoechstensBytes+umschlagBytes)
	formular, err := r.MultipartReader()
	if err != nil {
		return nil, err
	}
	for {
		teil, err := formular.NextPart()
		if err != nil || teil.FormName() == "file" {
			return teil, err
		}
	}
}

const nichtGespeichert = "Die Datei konnte nicht gespeichert werden."

// nichtAngekommen antwortet, wenn die Datei zu groß ist, unterwegs abbrach oder nicht auf die Platte ging.
func nichtAngekommen(w http.ResponseWriter, err error) {
	switch zuGross, platte := new(http.MaxBytesError), new(fs.PathError); {
	case errors.As(err, &zuGross):
		common.RespondError(w, http.StatusBadRequest, "Die Datei ist zu groß, höchstens 10 MB.")
	case errors.As(err, &platte):
		common.Gescheitert(w, err, nichtGespeichert)
	default:
		common.RespondError(w, http.StatusBadRequest, "Die Datei kam nicht vollständig an. Bitte versuchen Sie es noch einmal.")
	}
}

// ablegen speichert die Datei unter einem zufälligen Namen, nach Monaten geordnet, und liefert ihren
// Pfad im Upload-Verzeichnis und ihre Größe. os.Root führt nicht aus ihm hinaus.
func (h *Handler) ablegen(datei io.Reader, endung string) (string, int64, error) {
	wurzel, err := os.OpenRoot(h.config.Paths.UploadDir)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = wurzel.Close() }()
	ordner := filepath.Join("attachments", time.Now().Format("2006"), time.Now().Format("01"))
	if err := wurzel.MkdirAll(ordner, 0o750); err != nil {
		return "", 0, err
	}
	pfad := filepath.Join(ordner, rand.Text()+endung)
	ziel, err := wurzel.Create(pfad)
	if err != nil {
		return "", 0, err
	}
	groesse, err := io.Copy(ziel, datei)
	if err = cmp.Or(err, ziel.Close()); err != nil {
		h.loeschen(pfad)
		return "", 0, err
	}
	return pfad, groesse, nil
}

func (h *Handler) loeschen(pfad string) {
	wurzel, err := os.OpenRoot(h.config.Paths.UploadDir)
	if err == nil {
		err = errors.Join(wurzel.Remove(pfad), wurzel.Close())
	}
	if err != nil {
		slog.Error("Halber Anhang blieb liegen", "pfad", pfad, "error", err)
	}
}
