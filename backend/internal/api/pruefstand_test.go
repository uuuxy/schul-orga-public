package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"schul-orga/backend/internal/api/auth"
	"schul-orga/backend/internal/domain"
	"schul-orga/backend/internal/store"
)

// fla ist die Lehrkraft, mit der die Tests angemeldet sind.
var fla = domain.Lehrkraft{ID: 9, Email: "fla@schule.test", Kuerzel: "FLA"}

func asUser(r *http.Request, email, rolle string) *http.Request {
	ctx := context.WithValue(r.Context(), auth.CtxUserEmail, email)
	return r.WithContext(context.WithValue(ctx, auth.CtxUserRole, rolle))
}

func alsFLA(method, pfad, body string) *http.Request {
	return asUser(httptest.NewRequest(method, pfad, strings.NewReader(body)), fla.Email, domain.RoleTeacher)
}

func mitID(r *http.Request, id string) *http.Request {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
}

// abfrageLaeuftMock: FLA gehört zum Kollegium, und die Abfrage läuft nur für 27/28.
func abfrageLaeuftMock() *store.MockStore {
	m := &store.MockStore{}
	m.Lehrkraefte = []domain.Lehrkraft{fla, {ID: 7, Email: "pfl@schule.test", Kuerzel: "PFL"}}
	m.GetAbfrageFunc = func(_ context.Context, jahr string) (domain.Abfrage, error) {
		return domain.Abfrage{SchoolYear: jahr, Laeuft: jahr == "27/28"}, nil
	}
	return m
}

func ausfuehren(handler http.HandlerFunc, r *http.Request) *httptest.ResponseRecorder {
	rr := httptest.NewRecorder()
	handler(rr, r)
	return rr
}

// erwarte prüft den Status und liest die Antwort.
func erwarte[T any](t *testing.T, rr *httptest.ResponseRecorder, status int) (antwort T) {
	t.Helper()
	if rr.Code != status {
		t.Fatalf("Status %d, erwartet %d: %s", rr.Code, status, rr.Body)
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("%v: %s", err, rr.Body)
	}
	return antwort
}

// fehlertext der Antwort mit diesem Status.
func fehlertext(t *testing.T, rr *httptest.ResponseRecorder, status int) string {
	t.Helper()
	return erwarte[map[string]string](t, rr, status)["error"]
}

// alleFaecher liefert Fächer mit diesen Kennungen.
func alleFaecher(ids ...string) func(context.Context) ([]domain.Subject, error) {
	return func(context.Context) ([]domain.Subject, error) {
		faecher := make([]domain.Subject, len(ids))
		for i, id := range ids {
			faecher[i] = domain.Subject{ID: id, Name: id}
		}
		return faecher, nil
	}
}
