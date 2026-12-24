package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/mail"
	"schul-orga/backend/internal/store"
)

func TestKategorieAnlegen(t *testing.T) {
	for name, f := range map[string]struct {
		body   string
		fehler error
		status int
	}{
		"gut":            {`{"name":" Konzert ","color":"#4285f4"}`, nil, http.StatusOK},
		"kein JSON":      {`Konzert`, nil, http.StatusBadRequest},
		"ohne Namen":     {`{"name":"  ","color":"#4285F4"}`, nil, http.StatusBadRequest},
		"langer Name":    {`{"name":"` + strings.Repeat("ä", 61) + `","color":"#4285F4"}`, nil, http.StatusBadRequest},
		"60 Umlaute":     {`{"name":"` + strings.Repeat("ä", 60) + `","color":"#4285F4"}`, nil, http.StatusOK},
		"ohne Farbe":     {`{"name":"Konzert"}`, nil, http.StatusBadRequest},
		"Farbe ohne #":   {`{"name":"Konzert","color":"4285F4"}`, nil, http.StatusBadRequest},
		"kurze Farbe":    {`{"name":"Konzert","color":"#FFF"}`, nil, http.StatusBadRequest},
		"fremde Zeichen": {`{"name":"Konzert","color":"#42G5F4"}`, nil, http.StatusBadRequest},
		"gibt es schon":  {`{"name":"Konzert","color":"#4285F4"}`, fmt.Errorf("CreateCategory: %w", domain.ErrDuplicate), http.StatusConflict},
		"Datenbank weg":  {`{"name":"Konzert","color":"#4285F4"}`, errors.New("weg"), http.StatusInternalServerError},
	} {
		t.Run(name, func(t *testing.T) {
			m := &store.MockStore{}
			m.CreateCategoryFunc = func(_ context.Context, k domain.Category) error {
				if f.status == http.StatusBadRequest || k.Name != strings.TrimSpace(k.Name) {
					t.Errorf("gespeichert: %+v", k)
				}
				return f.fehler
			}
			rr := ausfuehren((&Handler{store: m}).HandleCreateCategory, alsFLA(http.MethodPost, "/x", f.body))
			if rr.Code != f.status {
				t.Errorf("%d, erwartet %d: %s", rr.Code, f.status, rr.Body)
			}
		})
	}
}

// Vergebener Name, fester Name und eine Kategorie, die jemand inzwischen gelöscht hat, sind keine
// Serverfehler.
func TestKategorieAendernUndLoeschen(t *testing.T) {
	for fehler, status := range map[error]int{
		nil: http.StatusOK, domain.ErrDuplicate: http.StatusConflict, domain.ErrFesteKategorie: http.StatusConflict, sql.ErrNoRows: http.StatusNotFound,
	} {
		m := &store.MockStore{}
		m.UpdateCategoryFunc = func(_ context.Context, k domain.Category) error {
			if k.ID != 7 {
				t.Errorf("die Nummer kommt aus der Adresse, kam %d", k.ID)
			}
			return fehler
		}
		m.DeleteCategoryFunc = func(context.Context, int) error { return fehler }
		h := &Handler{store: m}
		if rr := ausfuehren(h.HandleUpdateCategory, mitID(alsFLA(http.MethodPut, "/x", `{"id":9,"name":"Konzert","color":"#4285F4"}`), "7")); rr.Code != status {
			t.Errorf("ändern bei %v: %d %s", fehler, rr.Code, rr.Body)
		}
		if rr := ausfuehren(h.HandleDeleteCategory, mitID(alsFLA(http.MethodDelete, "/x", ""), "7")); rr.Code != status {
			t.Errorf("löschen bei %v: %d %s", fehler, rr.Code, rr.Body)
		}
	}
}

func TestAbteilungSpeichernUndLoeschen(t *testing.T) {
	var gespeichert domain.Department
	var fehler error
	m := &store.MockStore{UpdateDepartmentFunc: func(_ context.Context, a domain.Department, _ string) error { gespeichert = a; return fehler }}
	h := NewHandler(m, &mail.MockNotifier{}, &config.Config{})
	speichern := func(body string) int {
		return ausfuehren(h.HandleUpdateDepartment, alsFLA(http.MethodPost, "/x", body)).Code
	}
	if code := speichern(`{"id":"gymnasium","name":" Gymnasium ","manager_email":" Leitung@Schule.test ","vertretung_email":"V@schule.test"}`); code != http.StatusOK {
		t.Fatalf("Status %d", code)
	}
	if gespeichert.Name != "Gymnasium" || gespeichert.ManagerEmail != "leitung@schule.test" || gespeichert.Vertretung != "v@schule.test" {
		t.Errorf("gespeichert: %+v", gespeichert)
	}
	for _, body := range []string{`{"name":"Gymnasium"}`, `{"id":"gymnasium","name":" "}`, `{"id":`} {
		if code := speichern(body); code != http.StatusBadRequest {
			t.Errorf("%s: %d", body, code)
		}
	}
	fehler = errors.New("weg")
	if code := speichern(`{"id":"gymnasium","name":"Gymnasium"}`); code != http.StatusInternalServerError {
		t.Errorf("Datenbank weg: %d", code)
	}
	m.DeleteDepartmentFunc = func(_ context.Context, id string) error {
		if id != "mint zweig" {
			return sql.ErrNoRows
		}
		return nil
	}
	for id, status := range map[string]int{"mint%20zweig": http.StatusOK, "weg": http.StatusNotFound} {
		if rr := ausfuehren(h.HandleDeleteDepartment, mitID(alsFLA(http.MethodDelete, "/x", ""), id)); rr.Code != status {
			t.Errorf("%s gelöscht: %d", id, rr.Code)
		}
	}
}

// Die eigene Administration gibt niemand ab: Sonst könnte am Ende keiner mehr Rollen vergeben.
func TestRolleVergeben(t *testing.T) {
	var gespeichert string
	m := &store.MockStore{}
	m.UpdateUserRoleFunc = func(_ context.Context, adresse, rolle string) error { gespeichert = adresse + "=" + rolle; return nil }
	h := &Handler{store: m}
	for _, f := range []struct {
		body, soll string
		status     int
	}{
		{`{"email":" Weber@Schule.test ","role":"ADMIN"}`, "weber@schule.test=admin", http.StatusOK},
		{`{"email":"weber@schule.test","role":"teacher"}`, "weber@schule.test=teacher", http.StatusOK},
		{`{"email":"sl@schule.test","role":"admin"}`, "sl@schule.test=admin", http.StatusOK},
		{`{"email":"SL@schule.test","role":"teacher"}`, "", http.StatusForbidden},
		{`{"email":"weber@schule.test","role":"chef"}`, "", http.StatusBadRequest},
		{`{"email":"weber","role":"admin"}`, "", http.StatusBadRequest},
	} {
		gespeichert = ""
		rr := ausfuehren(h.HandleUpdateRole, asUser(alsFLA(http.MethodPost, "/x", f.body), "sl@schule.test", domain.RoleAdmin))
		if rr.Code != f.status || gespeichert != f.soll {
			t.Errorf("%s: %d, gespeichert %q: %s", f.body, rr.Code, gespeichert, rr.Body)
		}
	}
	m.GetAllRolesFunc = func(context.Context) (map[string]string, error) {
		return map[string]string{"sl@schule.test": "admin"}, nil
	}
	if rollen := erwarte[map[string]string](t, ausfuehren(h.HandleGetRoles, alsFLA(http.MethodGet, "/x", "")), http.StatusOK); rollen["sl@schule.test"] != "admin" {
		t.Errorf("Rollen: %v", rollen)
	}
}
