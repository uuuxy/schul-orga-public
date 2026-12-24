package live

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"schul-orga/backend/internal/domain"
)

func verbinden(t *testing.T, h *Hub, adresse, rolle string) *Verbindung {
	t.Helper()
	v, ok := h.Verbinden(domain.Person{Adresse: adresse, Rolle: rolle})
	if !ok {
		t.Fatalf("%s konnte sich nicht verbinden", adresse)
	}
	return v
}

// angekommen liest, was wartet, ohne zu blockieren.
func angekommen(v *Verbindung) string {
	arten := []string{}
	for {
		select {
		case e, offen := <-v.Ereignisse():
			if !offen {
				return strings.Join(append(arten, "getrennt"), " ")
			}
			arten = append(arten, e.Art)
		default:
			return strings.Join(arten, " ")
		}
	}
}

func TestHub_WerWasBekommt(t *testing.T) {
	h := NeuerHub()
	leitung := verbinden(t, h, "sl@schule.test", domain.RoleAdmin)
	buero := verbinden(t, h, "buero@schule.test", domain.RoleStaff)
	lehrkraft := verbinden(t, h, "LK@schule.test", "teacher")
	ohneAdresse := verbinden(t, h, "", "teacher")

	h.AnAlle(Ereignis{Art: Antraege})
	h.AnAdressen([]string{" lk@Schule.test ", ""}, Ereignis{Art: AntragGeaendert})
	h.AnAdministration(Ereignis{Art: Zuteilung})

	for name, f := range map[string]struct {
		v    *Verbindung
		will string
	}{
		"Schulleitung": {leitung, "antraege zuteilung"},
		"Büro":         {buero, "antraege"},
		"Lehrkraft":    {lehrkraft, "antraege antrag_geaendert"},
		"ohne Adresse": {ohneAdresse, "antraege"},
	} {
		if got := angekommen(f.v); got != f.will {
			t.Errorf("%s bekam %q, erwartet %q", name, got, f.will)
		}
	}
}

// Ein neues Fenster lädt seine Daten, bevor die Verbindung steht. Was gerade eben geschah, bekommt es
// nachgereicht, aber nur, was es auch sonst bekommen hätte.
func TestHub_ReichtNachWasGeradeEbenGeschah(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NeuerHub()
		h.AnAlle(Ereignis{Art: Klassen})
		time.Sleep(nachhall)
		h.AnAlle(Ereignis{Art: Wunsch})
		h.AnAdministration(Ereignis{Art: Zuteilung})
		if got := angekommen(verbinden(t, h, "sl@schule.test", domain.RoleAdmin)); got != "wunsch zuteilung" {
			t.Errorf("Schulleitung: %q", got)
		}
		if got := angekommen(verbinden(t, h, "lk@schule.test", "teacher")); got != "wunsch" {
			t.Errorf("Lehrkraft: %q", got)
		}
		for range 3 * puffer { // mehr, als in ein Fenster passt: Verbinden darf nicht hängen
			h.AnAlle(Ereignis{Art: Antraege})
		}
		if got := angekommen(verbinden(t, h, "buero@schule.test", domain.RoleStaff)); strings.Count(got, Antraege) != hoechstensZurueck {
			t.Errorf("Büro: %q", got)
		}
	})
}

// Wer nicht mitkommt, wird getrennt: Der Browser verbindet sich neu und lädt alles nach, statt
// still etwas zu verpassen.
func TestHub_TrenntWerNichtMitkommt(t *testing.T) {
	h := NeuerHub()
	langsam := verbinden(t, h, "langsam@schule.test", "teacher")
	for range puffer + 1 {
		h.AnAlle(Ereignis{Art: Antraege})
	}
	if got := angekommen(langsam); !strings.HasSuffix(got, "getrennt") {
		t.Errorf("die volle Verbindung blieb offen: %q", got)
	}
	h.AnAlle(Ereignis{Art: Antraege}) // darf nicht in den geschlossenen Kanal schreiben
	h.Trennen(langsam)
}

func TestHub_GrenzeJePerson(t *testing.T) {
	h := NeuerHub()
	var letzte *Verbindung
	for range jePerson {
		letzte = verbinden(t, h, "eine@schule.test", "teacher")
	}
	if _, ok := h.Verbinden(domain.Person{Adresse: "Eine@schule.test"}); ok {
		t.Error("über der Grenze durfte sich dieselbe Person noch verbinden")
	}
	verbinden(t, h, "andere@schule.test", "teacher")
	h.Trennen(letzte)
	verbinden(t, h, "eine@schule.test", "teacher")
}

func TestHub_Beenden(t *testing.T) {
	h := NeuerHub()
	v := verbinden(t, h, "lk@schule.test", "teacher")
	h.Beenden()
	h.Beenden()
	if got := angekommen(v); got != "getrennt" {
		t.Errorf("nach dem Beenden: %q", got)
	}
	if _, ok := h.Verbinden(domain.Person{Adresse: "lk@schule.test"}); ok {
		t.Error("nach dem Beenden nimmt der Hub noch Verbindungen an")
	}
}

// Der Strom über eine echte Verbindung: Format der Ereignisse, sofortige Zustellung, Abmeldung.
func TestStrom(t *testing.T) {
	h := NeuerHub()
	server := httptest.NewServer(h.Strom(func(*http.Request) domain.Person {
		return domain.Person{Adresse: "lk@schule.test", Rolle: "teacher"}
	}))
	defer server.Close()

	antwort, err := http.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if typ := antwort.Header.Get("Content-Type"); typ != "text/event-stream" {
		t.Errorf("Content-Type %q", typ)
	}
	zeilen := bufio.NewScanner(antwort.Body)
	lesen := func() string {
		teile := []string{}
		for zeilen.Scan() && zeilen.Text() != "" {
			teile = append(teile, zeilen.Text())
		}
		return strings.Join(teile, " | ")
	}
	if got := lesen(); got != "event: verbunden | data: null" {
		t.Errorf("Begrüßung: %q", got)
	}
	h.AnAlle(Ereignis{Art: Wunsch, Inhalt: make(chan int)}) // nicht lesbar: fällt aus, die Verbindung bleibt
	h.AnAlle(Ereignis{Art: AntragGeaendert, Inhalt: map[string]int{"id": 7}})
	if got := lesen(); got != `event: antrag_geaendert | data: {"id":7}` {
		t.Errorf("Ereignis: %q", got)
	}

	_ = antwort.Body.Close()
	for range 100 {
		h.mu.Lock()
		offen := len(h.offen)
		h.mu.Unlock()
		if offen == 0 {
			return
		}
		h.AnAlle(Ereignis{Art: Antraege})
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("die geschlossene Verbindung blieb angemeldet")
}

func TestStrom_LehntZuVieleFensterAb(t *testing.T) {
	h := NeuerHub()
	h.Beenden()
	rec := httptest.NewRecorder()
	h.Strom(func(*http.Request) domain.Person { return domain.Person{} })(rec, httptest.NewRequest(http.MethodGet, "/api/events", nil))
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("Status %d", rec.Code)
	}
}
