// hub.go – die eine Live-Verbindung der App (Server-Sent Events, GET /api/events): Ändert sich
// etwas, bekommen offene Fenster ein Ereignis und zeigen sofort den neuen Stand.
//
// Was jemand bekommt, entscheidet der Hub beim Senden: Anträge an alle, aber ohne zu sagen, an
// welchem sich etwas geändert hat; ein bestimmter Antrag nur an die Beteiligten; Wünsche an alle,
// Zuteilungen nur an die Administration: Vor der Veröffentlichung sind sie ihr Arbeitsstand.
package live

import (
	"strings"
	"sync"
	"time"

	"schul-orga/backend/internal/domain"
)

// Ereignis ist, was der Browser bekommt. Die Arten kennt er aus frontend/src/lib/api/live.svelte.ts.
type Ereignis struct {
	Art    string
	Inhalt any
}

const (
	// Antraege: An den Anträgen hat sich etwas geändert. Offene Listen laden neu.
	Antraege = "antraege"
	// AntragGeaendert: ein Antrag, an dem die Person beteiligt ist.
	AntragGeaendert = "antrag_geaendert"
	// Planungsstand: Die Abfrage der Einsatzwünsche, ihre Frist oder die Veröffentlichung hat sich geändert.
	Planungsstand = "planungsstand"
	// Klassen: Die Klassen eines Schuljahrs haben sich geändert. Offene Matrizen laden neu.
	Klassen = "klassen"
	// Wunsch und Zuteilung der Planung, gespeichert oder gelöscht.
	Wunsch             = "wunsch"
	WunschGeloescht    = "wunsch_geloescht"
	Zuteilung          = "zuteilung"
	ZuteilungGeloescht = "zuteilung_geloescht"
	// Zuteilungen: viele auf einmal, aus dem Vorschlag. Das Cockpit lädt neu.
	Zuteilungen = "zuteilungen"
)

const (
	// jePerson: so viele Fenster darf jemand offen haben. Gezählt wird je Person, nicht je Adresse
	// im Netz: Die ganze Schule teilt sich eine.
	jePerson = 20
	// puffer: so viele Ereignisse dürfen auf eine langsame Leitung warten.
	puffer = 64
	// nachhall: Ein neues Fenster holt seine Daten, während sich die Verbindung noch aufbaut. Was in
	// diesem Augenblick jemand anderes speichert, fehlte ihm sonst bis zum Neuladen; darum bekommt es
	// die letzten Ereignisse nachgereicht. Ein Ereignis zweimal zu bekommen schadet nicht.
	nachhall          = 10 * time.Second
	hoechstensZurueck = 32
)

// Verbindung ist ein offenes Fenster.
type Verbindung struct {
	person     domain.Person
	ereignisse chan Ereignis
}

// Ereignisse liefert, was für das Fenster ankommt. Der Kanal schließt, wenn der Server herunterfährt
// oder das Fenster nicht mitkommt; der Browser verbindet sich dann neu und lädt alles nach.
func (v *Verbindung) Ereignisse() <-chan Ereignis { return v.ereignisse }

// Hub verteilt Ereignisse an die offenen Fenster. Ein nil-Hub tut nichts (Tests).
type Hub struct {
	mu      sync.Mutex
	offen   map[*Verbindung]bool
	zuletzt []gesendet
	zu      bool
}

// gesendet ist ein Ereignis der letzten Sekunden und für wen es war.
type gesendet struct {
	ereignis Ereignis
	fuer     func(domain.Person) bool
	um       time.Time
}

// NeuerHub legt einen Hub ohne Verbindungen an.
func NeuerHub() *Hub { return &Hub{offen: map[*Verbindung]bool{}} }

// Verbinden meldet ein Fenster an; false, wenn die Person schon zu viele offen hat oder der
// Server herunterfährt.
func (h *Hub) Verbinden(p domain.Person) (*Verbindung, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	eigene := 0
	for v := range h.offen {
		if strings.EqualFold(v.person.Adresse, p.Adresse) {
			eigene++
		}
	}
	if h.zu || eigene >= jePerson {
		return nil, false
	}
	v := &Verbindung{person: p, ereignisse: make(chan Ereignis, puffer)}
	h.offen[v] = true
	for _, g := range h.zuletzt {
		if time.Since(g.um) < nachhall && g.fuer(p) {
			v.ereignisse <- g.ereignis
		}
	}
	return v, true
}

// Trennen meldet ein Fenster ab.
func (h *Hub) Trennen(v *Verbindung) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.offen, v)
}

// AnAlle schickt ein Ereignis jedem offenen Fenster.
func (h *Hub) AnAlle(e Ereignis) { h.senden(e, func(domain.Person) bool { return true }) }

// AnAdministration schickt ein Ereignis nur denen, die planen.
func (h *Hub) AnAdministration(e Ereignis) {
	h.senden(e, func(p domain.Person) bool { return p.Rolle == domain.RoleAdmin })
}

// AnAdressen schickt ein Ereignis nur diesen Personen.
func (h *Hub) AnAdressen(adressen []string, e Ereignis) {
	an := map[string]bool{}
	for _, a := range adressen {
		an[strings.ToLower(strings.TrimSpace(a))] = true
	}
	delete(an, "")
	h.senden(e, func(p domain.Person) bool { return an[strings.ToLower(p.Adresse)] })
}

func (h *Hub) senden(e Ereignis, fuer func(domain.Person) bool) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.zuletzt = append(h.zuletzt[max(0, len(h.zuletzt)-hoechstensZurueck+1):], gesendet{ereignis: e, fuer: fuer, um: time.Now()})
	for v := range h.offen {
		if !fuer(v.person) {
			continue
		}
		select {
		case v.ereignisse <- e:
		default:
			h.schliessen(v)
		}
	}
}

// Beenden trennt alle Fenster und nimmt keine neuen mehr an.
func (h *Hub) Beenden() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.zu = true
	for v := range h.offen {
		h.schliessen(v)
	}
}

func (h *Hub) schliessen(v *Verbindung) {
	delete(h.offen, v)
	close(v.ereignisse)
}
