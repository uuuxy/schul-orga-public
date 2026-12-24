// Datei: task_read.go – Lesen/Abfragen von Aufgaben (Listen & Tracking).
package tasks

import (
	"log/slog"
	"net/http"
	"strconv"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/util"

	"github.com/go-chi/chi/v5"
)

// zahlAb1 liest eine Zahl ab 1 aus der Adresse, sonst gilt die Vorgabe.
func zahlAb1(text string, vorgabe int) int {
	if n, err := strconv.Atoi(text); err == nil && n > 0 {
		return n
	}
	return vorgabe
}

// hoechstensAnzahl: mehr schickt der Server auf einmal nicht. Der Eingang verlangt genau so viele
// (inboxState.svelte.ts), und wer im Archiv dort ankommt, findet mit der Suche schneller ans Ziel.
const hoechstensAnzahl = 1000

// GetTasks liefert die Antragsliste der Schulleitung seitenweise, gefiltert und sortiert; mit
// archiv=true die Anträge im Archiv.
func (h *Handler) GetTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page := zahlAb1(q.Get("page"), 1)
	limit := min(zahlAb1(q.Get("limit"), 20), hoechstensAnzahl)

	filter := domain.TaskFilter{
		Archiv:      q.Get("archiv") == "true",
		Status:      domain.TaskStatus(q.Get("status")),
		SearchQuery: q.Get("q"),
		DateFrom:    q.Get("date_from"),
		DateTo:      q.Get("date_to"),
		SortBy:      q.Get("sort_by"),
		SortOrder:   q.Get("sort_order"),
		Category:    q.Get("category"),
		SkipCounts:  q.Get("skip_counts") == "true",
	}

	result, err := h.store.GetTasksPaginated(r.Context(), filter, page, limit)
	if err != nil {
		common.Gescheitert(w, err, "Die Anträge konnten nicht geladen werden.")
		return
	}

	// Ohne die Zahlen am Filter bleibt die Liste brauchbar.
	var counts map[string]int
	if !filter.SkipCounts {
		if counts, err = h.store.GetTaskCounts(r.Context()); err != nil {
			slog.Warn("Zahlen der Antragsliste konnten nicht geladen werden", "error", err)
		}
	}

	mitRechten(auth.Person(r), result.Data)
	response := TaskListResponse{
		Data:   result.Data,
		Meta:   result.Meta,
		Counts: counts,
	}

	// Disable caching to ensure realtime updates (SSE) always fetch fresh data
	util.SetNoCacheHeaders(w)

	common.RespondJSON(w, http.StatusOK, response)
}

// AntragLesen gibt der Schulleitung einen Antrag mit allem, was sie sieht (GET /api/tasks/{id}).
func (h *Handler) AntragLesen(w http.ResponseWriter, r *http.Request) {
	antrag := AntragAus(r)
	antrag.Darf = domain.RechteAmAntrag(auth.Person(r), antrag).Liste()
	util.SetNoCacheHeaders(w)
	common.RespondJSON(w, http.StatusOK, antrag)
}

// AntragZumStatusLink: GET /tasks/track/{token}, der Stand für die Lehrkraft hinter dem Link aus
// ihrer Bestätigung, ohne Anmeldung.
func (h *Handler) AntragZumStatusLink(w http.ResponseWriter, r *http.Request) {
	antrag, err := h.store.GetTaskByTrackingToken(r.Context(), chi.URLParam(r, "token"))
	if err != nil {
		common.RespondError(w, http.StatusNotFound, "Dieser Link ist ungültig oder abgelaufen.")
		return
	}
	util.SetNoCacheHeaders(w)
	common.RespondJSON(w, http.StatusOK, PublicTaskResponse{Task: antrag.ToPublicDTO()})
}
