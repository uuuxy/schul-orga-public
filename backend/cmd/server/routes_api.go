// routes_api.go – Zentrale HTTP-Routen-Registrierung.
//
// Ordnet alle API-Endpunkte den Handlern zu, gruppiert nach Zugriffsebene.
package main

import (
	"schul-orga/backend/internal/api"

	"github.com/go-chi/chi/v5"
)

// registerAPIRoutes hängt alles unter /api ein.
func registerAPIRoutes(r chi.Router, h *api.Handler) {
	r.Route("/api", func(r chi.Router) {
		// Anfragen höchstens 1 MB groß; Dateien haben ihre eigene Grenze im Handler.
		r.Use(api.BodyLimit(1<<20, []string{"/api/attachments/upload", "/api/admin/teachers/import", "/api/planung/faecher/import"}))

		r.Get("/health", h.HealthCheck)
		r.Group(func(r chi.Router) {
			r.Use(h.GeneralRateLimit)
			registerPublicRoutes(r, h)
		})
		registerFormularRoutes(r, h)
		registerPlanningRoutes(r, h)
		registerSchulleitungRoutes(r, h)
		registerAntragRoutes(r, h)
		registerAdminRoutes(r, h)
	})
}

// angemeldet: nur mit gültiger Sitzung, gebremst je Person; ändern nur mit dem Schlüssel der Sitzung.
func angemeldet(h *api.Handler) chi.Middlewares {
	return chi.Middlewares{h.Auth.AuthMiddleware, h.GeneralRateLimit, h.Auth.CSRFProtection}
}

// registerPublicRoutes: was ohne Anmeldung geht.
func registerPublicRoutes(r chi.Router, h *api.Handler) {
	r.Get("/categories", h.GetCategories)
	// Läuft eine Abfrage? Ist eine Planung veröffentlicht? Kein Personenbezug.
	r.Get("/planung/stand", h.HandleGetPhasenstand)

	r.Post("/auth/imap-login", h.Auth.IMAPLogin)
	r.Post("/auth/logout", h.Auth.Logout) // auch mit abgelaufener Sitzung
	r.Get("/auth/check", h.Auth.CheckAuth)

	// Die Seiten hinter den Links aus den Mails: Der Schlüssel im Link weist aus, 256 zufällige Bit;
	// deshalb auch kein CSRF-Schutz.
	r.Post("/tasks/approve", h.Approvals.AntwortZumLink)
	r.Post("/tasks/approve/kommentar", h.Approvals.KommentarZumLink)
	r.Get("/tasks/approve/{token}", h.Approvals.AntragZumLink)
	r.Get("/tasks/approve/{token}/anhaenge/{anhang}", h.Approvals.AnhangZumLink)
	r.Get("/tasks/track/{token}", h.Tasks.AntragZumStatusLink)
}

// registerFormularRoutes: Anträge stellen und die eigenen sehen.
func registerFormularRoutes(r chi.Router, h *api.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(angemeldet(h)...)
		r.Use(h.TaskCreateRateLimit)
		r.Post("/tasks", h.Tasks.CreateTask)
		r.Post("/attachments/upload", h.Uploads.UploadAttachment)
	})

	// Eigene Anträge der Lehrkraft und der Hinweis auf ähnliche, „Meine Freigaben“ der Stellen und die
	// Schultermine nach Zweig (wessen Zweige jemand sieht, prüft der Handler); was sie an einem
	// einzelnen Antrag tun, steht in routes_antrag.go.
	r.Group(func(r chi.Router) {
		r.Use(angemeldet(h)...)
		r.Get("/tasks/mine", h.Tasks.GetMyTasks)
		r.Post("/tasks/check-duplicates", h.Tasks.CheckDuplicates)
		r.Get("/freigaben", h.Approvals.MeineFreigaben)
		r.Get("/zweigtermine", h.Tasks.GetZweigtermine)
		r.Get("/events", h.LiveStrom()) // die Live-Verbindung (api/live)
	})
}

// registerSchulleitungRoutes: was die Schulleitung über alle Anträge sieht und mit mehreren auf einmal
// tut; die Routen eines einzelnen Antrags stehen in routes_antrag.go.
func registerSchulleitungRoutes(r chi.Router, h *api.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(angemeldet(h)...)
		r.Use(h.Auth.NurSchulleitung)

		r.Get("/stellen", h.Approvals.Stellen)
		r.Get("/mailversand", h.HandleGetMailversand)
		r.Get("/tasks", h.Tasks.GetTasks)
		r.Get("/termine", h.Tasks.GetTermine)
		r.Post("/tasks/status", h.Tasks.MehrereEntscheiden)
		r.Post("/tasks/archive", h.Tasks.MehrereArchivieren)
	})
}

// registerAdminRoutes: die Einstellungen, nur für die Administration.
func registerAdminRoutes(r chi.Router, h *api.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(angemeldet(h)...)
		r.Use(h.Auth.NurAdministration)

		r.Get("/admin/roles", h.HandleGetRoles)
		r.Post("/admin/roles", h.HandleUpdateRole)
		r.Post("/admin/categories", h.HandleCreateCategory)
		r.Put("/admin/categories/{id}", h.HandleUpdateCategory)
		r.Delete("/admin/categories/{id}", h.HandleDeleteCategory)
		r.Get("/admin/departments", h.HandleGetDepartments)
		r.Post("/admin/departments", h.HandleUpdateDepartment)
		r.Delete("/admin/departments/{id}", h.HandleDeleteDepartment)

		// Das Kollegium
		r.Get("/admin/teachers", h.Kollegium.Liste)
		r.Post("/admin/teachers", h.Kollegium.Speichern)
		r.Delete("/admin/teachers/{id}", h.Kollegium.Entfernen)
		r.Post("/admin/teachers/import/vorschau", h.Kollegium.Vorschau)
		r.Post("/admin/teachers/import", h.Kollegium.Importieren)
	})
}
