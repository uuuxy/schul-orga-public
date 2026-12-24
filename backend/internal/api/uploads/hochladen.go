// hochladen.go – einen Anhang annehmen: prüfen, unter einem zufälligen Namen ablegen, eintragen.
package uploads

import (
	"cmp"
	"crypto/rand"
	"errors"
	"io"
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
)

// imBrowser: was der Browser selbst zeigt; alles andere lädt er herunter.
var imBrowser = []string{"image/jpeg", "image/png", "image/gif", "image/webp", "application/pdf", "text/plain"}

// erlaubt: Was eine Datei ist, sagt ihr Anfang, nicht ihr Name. Word, Excel und PowerPoint (docx,
// xlsx, pptx) sind dabei ZIP-Archive. Die alten Formate (doc, xls, ppt) lassen sich so nicht
// erkennen, sie bleiben draußen.
var erlaubt = append([]string{"application/zip"}, imBrowser...)

// UploadAttachment: POST /attachments/upload. Zu einem Antrag gehört der Anhang erst, wenn dieser
// gesendet ist; bis dahin räumt CleanupOrphanedAttachments ihn nach einem Tag wieder weg.
func (h *Handler) UploadAttachment(w http.ResponseWriter, r *http.Request) {
	datei, kopf, ok := empfangen(w, r)
	if !ok {
		return
	}
	defer func() { _ = datei.Close() }()

	anfang := make([]byte, 512)
	n, err := datei.ReadAt(anfang, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		common.Gescheitert(w, err, "Die Datei konnte nicht gelesen werden.")
		return
	}
	typ := http.DetectContentType(anfang[:n])
	if medientyp, _, _ := mime.ParseMediaType(typ); !slices.Contains(erlaubt, medientyp) {
		slog.Warn("Anhang abgelehnt", "typ", typ)
		common.RespondError(w, http.StatusBadRequest, "Diese Datei geht nicht. Erlaubt sind PDF, Bilder, Text und Office-Dateien (docx, xlsx, pptx).")
		return
	}
	pfad, err := h.ablegen(datei, filepath.Ext(kopf.Filename))
	if err != nil {
		common.Gescheitert(w, err, "Die Datei konnte nicht gespeichert werden.")
		return
	}
	anhang := domain.Attachment{Filename: kopf.Filename, Path: pfad, FileType: typ, Von: auth.Adresse(r)}
	if anhang.ID, err = h.store.CreateAttachment(r.Context(), anhang); err != nil {
		h.loeschen(pfad)
		common.Gescheitert(w, err, "Die Datei konnte nicht gespeichert werden.")
		return
	}
	// Ohne den Dateinamen: Darin stehen auch mal Namen von Schülerinnen und Schülern.
	slog.Info("Anhang hochgeladen", "attachment_id", anhang.ID, "bytes", kopf.Size, "typ", typ)
	common.RespondJSON(w, http.StatusCreated, anhang)
}

// empfangen liest die Datei aus dem Formular (Feld „file“). Kam sie nicht heil an, hat es schon
// geantwortet.
func empfangen(w http.ResponseWriter, r *http.Request) (multipart.File, *multipart.FileHeader, bool) {
	// Über das Handynetz brauchen 10 MB länger als die 20 Sekunden, die der Server sonst wartet. Kann
	// er die Frist nicht verlängern, bleibt es bei ihnen.
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(hoechstensLange))
	r.Body = http.MaxBytesReader(w, r.Body, hoechstensBytes+umschlagBytes)
	datei, kopf, err := r.FormFile("file")
	if zuGross := new(http.MaxBytesError); errors.As(err, &zuGross) {
		common.RespondError(w, http.StatusBadRequest, "Die Datei ist zu groß, höchstens 10 MB.")
		return nil, nil, false
	}
	if err != nil {
		common.RespondError(w, http.StatusBadRequest, "Die Datei kam nicht vollständig an. Bitte versuchen Sie es noch einmal.")
		return nil, nil, false
	}
	return datei, kopf, true
}

// ablegen speichert die Datei unter einem zufälligen Namen, nach Monaten geordnet, und liefert ihren
// Pfad im Upload-Verzeichnis. os.Root führt nicht aus ihm hinaus.
func (h *Handler) ablegen(datei io.Reader, endung string) (string, error) {
	wurzel, err := os.OpenRoot(h.config.Paths.UploadDir)
	if err != nil {
		return "", err
	}
	defer func() { _ = wurzel.Close() }()
	ordner := filepath.Join("attachments", time.Now().Format("2006"), time.Now().Format("01"))
	if err := wurzel.MkdirAll(ordner, 0o750); err != nil {
		return "", err
	}
	pfad := filepath.Join(ordner, rand.Text()+endung)
	ziel, err := wurzel.Create(pfad)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(ziel, datei)
	if err = cmp.Or(err, ziel.Close()); err != nil {
		h.loeschen(pfad)
		return "", err
	}
	return pfad, nil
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
