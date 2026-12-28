// anmeldebremse.go – Wie oft und wie viele zugleich sich anmelden dürfen.
//
// Der Mailserver der Schule ist ein Dovecot. Nach falschen Passwörtern lässt er jede weitere Anmeldung
// von derselben Adresse warten, bis zu 15 Sekunden, und für ihn kommen alle von diesem Server. Wer
// Passwörter durchprobiert, soll deshalb niemanden aussperren (28.12.2026, an einem echten nachgemessen).
package auth

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"schul-orga/backend/internal/api/common"
	"schul-orga/backend/internal/config"
	"schul-orga/backend/internal/util"
)

const (
	// anmeldenHoechstens: länger, als der Mailserver bremst, und kürzer, als der Browser wartet (30 s).
	anmeldenHoechstens = 20 * time.Second
	// falschJeAdresse: so viele falsche Passwörter in einer Minute nimmt der Server von einer Adresse,
	// mal LOGIN_RATE_LIMIT. Gelungene Anmeldungen zählen nicht: Aus der Schule kommen alle über dieselbe.
	falschJeAdresse = 4
	// zugleichJeAdresse: weniger als schulkonto.HoechstensZugleich, damit für andere Platz bleibt.
	zugleichJeAdresse = 20
)

// zuVieleVersuche bremst, wer an einem Konto Passwörter durchprobiert, ohne dabei die anderen in der
// Schule auszusperren; schreibt selbst die Fehlerantwort.
func (h *Handler) zuVieleVersuche(w http.ResponseWriter, r *http.Request, name string) bool {
	konto, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(name)), "@")
	return common.ZuViele(w, "anmelden", h.vonWo(r)+" "+konto, h.config.Security.LoginRateLimit)
}

// zuVieleFalsche bremst, wer Passwörter an vielen Konten durchprobiert; schreibt selbst die Fehlerantwort.
func (h *Handler) zuVieleFalsche(w http.ResponseWriter, r *http.Request) bool {
	return common.SchonZuViele(w, "falsch anmelden", h.vonWo(r), h.falscheJeAdresse())
}

func (h *Handler) falschesPasswort(r *http.Request) {
	common.Mitzaehlen("falsch anmelden", h.vonWo(r), h.falscheJeAdresse())
}

func (h *Handler) falscheJeAdresse() config.RateLimitConfig {
	jeKonto := h.config.Security.LoginRateLimit
	return config.RateLimitConfig{MaxRequests: falschJeAdresse * jeKonto.MaxRequests, Window: jeKonto.Window}
}

func (h *Handler) vonWo(r *http.Request) string {
	return util.GetClientIP(r, h.config.Security.TrustProxy)
}

// schlange lässt von einer Adresse nur wenige Anmeldungen zugleich zum Mailserver, die anderen warten.
type schlange struct {
	mu      sync.Mutex
	adresse map[string]*plaetze
}

type plaetze struct {
	belegt chan struct{}
	leute  int // drinnen und wartend
}

// anstellen wartet auf einen Platz; wer ihn hat, gibt ihn mit gehen zurück. Ist die Zeit vorher um,
// liefert es false.
func (s *schlange) anstellen(ctx context.Context, adresse string) (gehen func(), ok bool) {
	p := s.dazu(adresse)
	select {
	case p.belegt <- struct{}{}:
		return func() { <-p.belegt; s.weg(adresse) }, true
	case <-ctx.Done():
		s.weg(adresse)
		return nil, false
	}
}

func (s *schlange) dazu(adresse string) *plaetze {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.adresse == nil {
		s.adresse = map[string]*plaetze{}
	}
	p := s.adresse[adresse]
	if p == nil {
		p = &plaetze{belegt: make(chan struct{}, zugleichJeAdresse)}
		s.adresse[adresse] = p
	}
	p.leute++
	return p
}

func (s *schlange) weg(adresse string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p := s.adresse[adresse]; p.leute > 1 {
		p.leute--
		return
	}
	delete(s.adresse, adresse)
}
