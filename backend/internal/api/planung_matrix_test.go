package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"schul-orga/backend/internal/api/live"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

func TestGetMatrix_MitStundenJeZelle(t *testing.T) {
	m := planungsMock()
	h := &Handler{store: m}
	got := erwarte[map[string]any](t, ausfuehren(h.HandleGetMatrix, alsFLA(http.MethodGet, "/x?year=26/27", "")), http.StatusOK)
	if stunden := got["stunden_je_zelle"].(map[string]any); stunden["1-M"] != 4.0 || stunden["2-E"] != 2.0 {
		t.Errorf("Stunden: %v", stunden)
	}
	if _, da := got["curriculum_hours"]; da {
		t.Error("die Stundentafel bleibt im Server")
	}
	m.GetMatrixDataFunc = func(context.Context, string) (*domain.MatrixData, error) { return nil, errors.New("weg") }
	fehlertext(t, ausfuehren(h.HandleGetMatrix, alsFLA(http.MethodGet, "/x", "")), http.StatusInternalServerError)
}

// Das Kollegium und die Administration sehen, wer sich wo eingetragen hat, sonst niemand.
func TestGetWuensche_WerSieSieht(t *testing.T) {
	m := abfrageLaeuftMock()
	m.GetWishesFunc = func(_ context.Context, jahr string) ([]domain.Wish, error) {
		return []domain.Wish{{ID: 1, UserKuerzel: "PFL", SchoolYear: jahr}, {ID: 2, UserKuerzel: "FLA", SchoolYear: jahr}}, nil
	}
	h := &Handler{store: m}
	for _, f := range []struct {
		adresse, rolle string
		status         int
	}{
		{fla.Email, domain.RoleTeacher, http.StatusOK},
		{"sl@schule.test", domain.RoleAdmin, http.StatusOK},
		{"buero@schule.test", domain.RoleStaff, http.StatusForbidden},
		{"technik@schule.test", domain.RoleTeacher, http.StatusForbidden},
	} {
		rr := ausfuehren(h.HandleGetWuensche, asUser(alsFLA(http.MethodGet, "/x?year=27/28", ""), f.adresse, f.rolle))
		if f.status != http.StatusOK {
			fehlertext(t, rr, f.status)
		} else if wuensche := erwarte[[]domain.Wish](t, rr, f.status); len(wuensche) != 2 || wuensche[0].SchoolYear != "27/28" {
			t.Errorf("%s: %+v", f.adresse, wuensche)
		}
	}
}

// Ein Wunsch gehört immer der angemeldeten Lehrkraft, auch wenn die Anfrage eine andere nennt. Alle,
// die die Matrix offen haben, sehen ihn sofort.
func TestPostMeinWunsch(t *testing.T) {
	m := abfrageLaeuftMock()
	hub, cockpit, kollege := cockpitUndLehrkraft(t)
	var gespeichert domain.Wish
	m.SaveWishFunc = func(_ context.Context, w domain.Wish) (domain.Wish, error) {
		gespeichert = w
		w.ID, w.UserKuerzel = 3, "FLA"
		return w, nil
	}
	h := &Handler{store: m, live: hub}
	senden := func(body string) int {
		return ausfuehren(h.HandlePostMeinWunsch, alsFLA(http.MethodPost, "/x", body)).Code
	}
	if code := senden(`{"school_year":"27/28","class_id":4,"subject_id":"M","priority":2,"user_id":7,"user_kuerzel":"PFL"}`); code != http.StatusOK {
		t.Fatalf("Status %d", code)
	}
	if gespeichert.UserID != fla.ID || gespeichert.Priority != 2 {
		t.Errorf("gespeichert: %+v", gespeichert)
	}
	for wer, fenster := range map[string]*live.Verbindung{"Cockpit": cockpit, "Lehrkraft": kollege} {
		if w := erwarteEreignis(t, wer, fenster, live.Wunsch).(domain.Wish); w.ID != 3 || w.UserKuerzel != "FLA" {
			t.Errorf("%s: %+v", wer, w)
		}
	}
	for _, unvollstaendig := range []string{`{"school_year":"27/28","class_id":4,"subject_id":"M","priority":4}`, `{"school_year":"27/28","subject_id":"M","priority":1}`, `kein JSON`} {
		if code := senden(unvollstaendig); code != http.StatusBadRequest {
			t.Errorf("%s: %d", unvollstaendig, code)
		}
	}
	erwarteEreignis(t, "Cockpit", cockpit, "")
}

func TestDeleteMeinWunsch(t *testing.T) {
	m := abfrageLaeuftMock()
	hub, cockpit, _ := cockpitUndLehrkraft(t)
	m.DeleteWishFunc = func(_ context.Context, id, lehrkraft int, jahr string) error {
		if id == 3 && lehrkraft == fla.ID && jahr == "27/28" {
			return nil
		}
		return sql.ErrNoRows
	}
	h := &Handler{store: m, live: hub}
	for id, status := range map[string]int{"3": http.StatusOK, "4": http.StatusNotFound, "x": http.StatusNotFound} {
		if rr := ausfuehren(h.HandleDeleteMeinWunsch, mitID(alsFLA(http.MethodDelete, "/x?year=27/28", ""), id)); rr.Code != status {
			t.Errorf("Wunsch %s: %d %s", id, rr.Code, rr.Body)
		}
	}
	erwarteEreignis(t, "Cockpit", cockpit, live.WunschGeloescht)
	erwarteEreignis(t, "Cockpit", cockpit, "")
}

func TestGetPlanungslehrkraefte(t *testing.T) {
	m := &store.MockStore{}
	deputat := 25.0
	m.GetPlanungslehrkraefteFunc = func(context.Context, string) ([]domain.Planungslehrkraft, error) {
		return []domain.Planungslehrkraft{
			{Lehrkraft: fla, Faecher: []string{"Mathematik"}, Einsatzwuensche: domain.Einsatzwuensche{
				LehrkraftStunden: domain.LehrkraftStunden{Deputat: &deputat, Reduzierung: 2}, Sonstiges: domain.Sonstiges{Hinweis: "nicht die 7b"}}},
			{Lehrkraft: domain.Lehrkraft{ID: 7, Kuerzel: "PFL"}, Faecher: []string{}},
		}, nil
	}
	got := erwarte[[]map[string]any](t, ausfuehren((&Handler{store: m}).HandleGetPlanungslehrkraefte, alsFLA(http.MethodGet, "/x", "")), http.StatusOK)
	if l := got[0]; l["kuerzel"] != "FLA" || l["soll"] != 23.0 || l["hinweis"] != "nicht die 7b" || l["faecher"].([]any)[0] != "Mathematik" {
		t.Errorf("FLA: %v", l)
	}
	if l := got[1]; l["soll"] != nil || l["deputat"] != nil {
		t.Errorf("PFL hat nichts angegeben: %v", l)
	}
}
