// routes_planung.go – Alle Routen der Planung (Unterrichtsverteilung): was das Kollegium sieht und
// für sich einträgt, und die Planung selbst, nur für die Administration.
package main

import (
	"github.com/go-chi/chi/v5"

	"schul-orga/backend/internal/api"
)

func registerPlanningRoutes(r chi.Router, h *api.Handler) {
	r.Group(func(r chi.Router) {
		r.Use(angemeldet(h)...)
		registerKollegiumsplanung(r, h)
	})
	r.Group(func(r chi.Router) {
		r.Use(angemeldet(h)...)
		r.Use(h.Auth.NurAdministration)
		registerPlanungAdministration(r, h)
	})
}

// registerKollegiumsplanung: die Matrix mit den Wünschen aller und der Assistent „Meine
// Einsatzwünsche“. Unter „meine“ gilt immer die angemeldete Lehrkraft.
func registerKollegiumsplanung(r chi.Router, h *api.Handler) {
	r.Get("/planung/matrix", h.HandleGetMatrix)
	r.Get("/planung/wuensche", h.HandleGetWuensche)
	r.Route("/planung/meine", func(r chi.Router) {
		r.Post("/wuensche", h.HandlePostMeinWunsch)
		r.Delete("/wuensche/{id}", h.HandleDeleteMeinWunsch)
		r.Get("/faecher", h.HandleGetMeineFaecher)
		r.Put("/faecher", h.HandlePutMeineFaecher)
		r.Get("/einsatzwuensche", h.HandleGetMeineEinsatzwuensche)
		r.Put("/stunden", h.HandlePutMeineStunden)
		r.Put("/sonstiges", h.HandlePutMeinSonstiges)
		r.Get("/weiterfuehren", h.HandleGetWeiterfuehren)
		r.Post("/abgabe", h.HandleAbgeben)
		r.Get("/unterricht", h.HandleGetMeinUnterricht)
	})
}

// registerPlanungAdministration: die vier Schritte der Planungsseite und das Cockpit.
func registerPlanungAdministration(r chi.Router, h *api.Handler) {
	r.Get("/planung/ablauf", h.HandleGetAblauf)
	// „Vorbereiten“ …
	r.Get("/planung/klassen", h.HandleGetKlassen)
	r.Put("/planung/klassen", h.HandlePutKlassen)
	r.Post("/planung/klassen/vorlage", h.HandlePostKlassenvorlage)
	r.Put("/planung/kurse", h.HandlePutKurse)
	r.Post("/planung/faecher/import", h.HandleImportFaecher)
	// … „Wünsche sammeln“ …
	r.Post("/planung/abfrage", h.HandleStartAbfrage)
	r.Put("/planung/abfrage", h.HandlePutFrist)
	r.Post("/planung/abfrage/beenden", h.HandleBeendeAbfrage)
	r.Post("/planung/abfrage/erinnern", h.HandleErinnern)
	r.Get("/planung/einsatzwuensche", h.HandleExportEinsatzwuensche)
	// … „Verteilen“ (Cockpit) …
	r.Get("/planung/lehrkraefte", h.HandleGetPlanungslehrkraefte)
	r.Get("/planung/zuteilungen", h.HandleGetZuteilungen)
	r.Post("/planung/zuteilungen", h.HandlePostZuteilung)
	r.Delete("/planung/zuteilungen/{id}", h.HandleDeleteZuteilung)
	r.Get("/planung/vorschlag", h.HandleGetVorschlag)
	r.Post("/planung/vorschlag", h.HandleVorschlagUebernehmen)
	// … und „Abschließen“.
	r.Post("/planung/veroeffentlichen", h.HandleVeroeffentlichen)
	r.Post("/planung/zuruecknehmen", h.HandleZuruecknehmen)
	r.Get("/planung/untis", h.HandleExportUntis)
	r.Post("/planung/fortschreiben", h.HandleFortschreiben)
}
