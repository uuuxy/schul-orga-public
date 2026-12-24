// anhang.go – Die Anhänge eines Antrags ausliefern, an alle, die ihn sehen dürfen: angemeldet
// (Recht „sehen“, geprüft von tasks.Antragsrecht) oder als Stelle über den Link aus ihrer Mail.
package uploads

import (
	"log/slog"
	"mime"
	"net/http"
	"os"
	"slices"
	"strconv"

	"github.com/go-chi/chi/v5"

	"schul-orga/backend/internal/api/tasks"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"
)

// AnhangZeigen liefert einen Anhang des Antrags {id} (GET /api/tasks/{id}/anhaenge/{anhang}).
func (h *Handler) AnhangZeigen(w http.ResponseWriter, r *http.Request) {
	h.Ausliefern(w, r, tasks.AntragAus(r).Attachments)
}

// Ausliefern schickt den Anhang {anhang}, wenn er zu anhaenge gehört. Bilder, PDF und Text zeigt der
// Browser selbst, alles andere lädt er unter dem ursprünglichen Namen herunter.
func (h *Handler) Ausliefern(w http.ResponseWriter, r *http.Request, anhaenge []domain.Attachment) {
	id, _ := strconv.Atoi(chi.URLParam(r, "anhang"))
	i := slices.IndexFunc(anhaenge, func(a domain.Attachment) bool { return a.ID == id })
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	a := anhaenge[i]
	datei, stand, err := h.oeffnen(a.Path)
	if err != nil {
		slog.Error("Anhang nicht lesbar", "attachment_id", a.ID, "error", err)
		http.NotFound(w, r)
		return
	}
	defer func() { _ = datei.Close() }()

	art := "attachment"
	if medientyp, _, _ := mime.ParseMediaType(a.FileType); slices.Contains(imBrowser, medientyp) {
		art = "inline"
	}
	// Der Typ ist der beim Hochladen am Inhalt erkannte, nie einer, den der Name nahelegt.
	w.Header().Set("Content-Type", a.FileType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(art, map[string]string{"filename": a.Filename}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	util.SetNoCacheHeaders(w)
	http.ServeContent(w, r, "", stand.ModTime(), datei)
}

// oeffnen öffnet eine Datei im Upload-Verzeichnis. os.Root lässt weder „..“ noch einen Verweis
// hinaus, auch wenn ein Pfad in der Datenbank einmal falsch wäre.
func (h *Handler) oeffnen(pfad string) (*os.File, os.FileInfo, error) {
	wurzel, err := os.OpenRoot(h.config.Paths.UploadDir)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = wurzel.Close() }()
	datei, err := wurzel.Open(pfad)
	if err != nil {
		return nil, nil, err
	}
	stand, err := datei.Stat()
	if err != nil {
		_ = datei.Close()
		return nil, nil, err
	}
	return datei, stand, nil
}
