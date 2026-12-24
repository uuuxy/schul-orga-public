// routes_antrag.go – Die Routen eines einzelnen Antrags. Was jemand an einem Antrag darf,
// entscheidet nicht eine Routengruppe nach Rolle, sondern domain.RechteAmAntrag: Jede Route nennt
// das Recht, das sie braucht, und h.Tasks.Antragsrecht prüft es am Antrag {id} (Schritt 8). So
// erreicht dieselbe Route Lehrkraft, Stelle und Schulleitung, je nachdem, was sie dürfen.
package main

import (
	"schul-orga/backend/internal/api"
	"schul-orga/backend/internal/domain"

	"github.com/go-chi/chi/v5"
)

// registerAntragRoutes registriert die Routen unter /tasks/{id}.
func registerAntragRoutes(r chi.Router, h *api.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(angemeldet(h)...)
		darf := h.Tasks.Antragsrecht

		// Alle, die am Antrag beteiligt sind
		r.With(darf(domain.RechtSehen)).Get("/tasks/{id}/anhaenge/{anhang}", h.Uploads.AnhangZeigen)
		r.With(darf(domain.RechtKommentieren)).Post("/tasks/{id}/kommentare", h.Tasks.KommentarSchreiben)

		// Lehrkraft, die ihn gestellt hat, und Schulleitung: ändern über das Formular
		r.With(darf(domain.RechtBearbeiten)).Get("/tasks/{id}/formular", h.Tasks.FormularLaden)
		r.With(darf(domain.RechtBearbeiten)).Put("/tasks/{id}", h.Tasks.UpdateTask)

		// Schulleitung
		r.With(darf(domain.RechtIntern)).Get("/tasks/{id}", h.Tasks.AntragLesen)
		r.With(darf(domain.RechtEntscheiden)).Patch("/tasks/{id}/status", h.Tasks.Entscheiden)
		r.With(darf(domain.RechtIntern)).Patch("/tasks/{id}/notes", h.Tasks.NotizenSpeichern)
		r.With(darf(domain.RechtIntern)).Get("/tasks/{id}/approvals", h.Approvals.Beteiligungen)
		r.With(darf(domain.RechtBeteiligen)).Post("/tasks/{id}/approvals", h.Approvals.Beteiligen)
		r.With(darf(domain.RechtBeteiligen)).Delete("/tasks/{id}/approvals/{role}", h.Approvals.Entfernen)
		r.With(darf(domain.RechtArchivieren)).Post("/tasks/{id}/archive", h.Tasks.Archivieren)
		r.With(darf(domain.RechtArchivieren)).Post("/tasks/{id}/unarchive", h.Tasks.AusDemArchiv)

		// Lehrkraft, die ihn gestellt hat, und beteiligte Stelle
		r.With(darf(domain.RechtZurueckziehen)).Post("/tasks/{id}/withdraw", h.Tasks.WithdrawMyTask)
		r.With(darf(domain.RechtAntworten)).Post("/tasks/{id}/antwort", h.Approvals.AntwortAlsStelle)
	})
}
