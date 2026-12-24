// vorschlag.go – Der automatische Vorschlag: aus Wünschen und Stunden werden Zuteilungen.
package stunden

import (
	"cmp"
	"slices"

	"schul-orga/backend/internal/domain"
)

// offeneZelle: ein Fach in einer Klasse, das niemand von Hand zugeteilt hat.
type offeneZelle struct {
	Zelle
	stunden  float64
	wuensche []domain.Wish
	bekommt  *domain.Wish
	konflikt []domain.Wish
}

// Vorschlagen geht die Stufen der Reihe nach durch, erst „Sehr gern“, zuletzt „Wenn nötig“, und
// teilt zu, wo auf einer Stufe genau eine Lehrkraft übrig ist. Wünschen es sich mehrere gleich
// stark, entscheidet die Schulleitung. Wer seine Stunden schon hat, zählt nicht mehr mit; ohne
// angegebenes Deputat gibt es keine Grenze. Auf jeder Stufe kommt zuerst, was die wenigsten wollen.
// Was von Hand zugeteilt ist, bleibt und zählt mit.
func Vorschlagen(m *domain.MatrixData, wuensche []domain.Wish, zuteilungen []domain.Zuteilung, kollegium []domain.Planungslehrkraft) domain.Vorschlag {
	tafel := NeueTafel(m)
	vonHand := slices.DeleteFunc(slices.Clone(zuteilungen), func(z domain.Zuteilung) bool { return z.Herkunft != domain.HerkunftHand })
	frei := freieStunden(tafel, vonHand, kollegium)
	zellen := offeneZellen(m, tafel, wuensche, vonHand)

	reihenfolge := slices.Clone(zellen)
	slices.SortStableFunc(reihenfolge, func(a, b *offeneZelle) int { return cmp.Compare(len(a.wuensche), len(b.wuensche)) })
	for stufe := 1; stufe <= 3; stufe++ {
		for _, z := range reihenfolge {
			z.entscheide(stufe, frei)
		}
	}
	return ergebnis(zellen)
}

func (z *offeneZelle) entscheide(stufe int, frei map[int]float64) {
	if z.bekommt != nil || z.konflikt != nil {
		return
	}
	var kandidaten []domain.Wish
	for _, w := range z.wuensche {
		if rest, begrenzt := frei[w.UserID]; w.Priority == stufe && (!begrenzt || z.stunden <= rest) {
			kandidaten = append(kandidaten, w)
		}
	}
	switch len(kandidaten) {
	case 0:
	case 1:
		z.bekommt = &kandidaten[0]
		if _, begrenzt := frei[z.bekommt.UserID]; begrenzt {
			frei[z.bekommt.UserID] -= z.stunden
		}
	default:
		z.konflikt = kandidaten
	}
}

// freieStunden: was jeder Lehrkraft mit angegebenem Deputat bis zu ihrem Soll noch fehlt.
func freieStunden(tafel Tafel, vonHand []domain.Zuteilung, kollegium []domain.Planungslehrkraft) map[int]float64 {
	frei := map[int]float64{}
	for _, l := range kollegium {
		if soll := Soll(l.LehrkraftStunden); soll != nil {
			frei[l.ID] = *soll
		}
	}
	for _, z := range vonHand {
		if _, begrenzt := frei[z.UserID]; begrenzt {
			frei[z.UserID] -= float64(tafel.Stunden(z.ClassID, z.SubjectID))
		}
	}
	return frei
}

// offeneZellen in der Reihenfolge der Matrix: mit Stunden oder mit einem Wunsch, ohne Zuteilung von Hand.
func offeneZellen(m *domain.MatrixData, tafel Tafel, wuensche []domain.Wish, vonHand []domain.Zuteilung) []*offeneZelle {
	vergeben := map[Zelle]bool{}
	for _, z := range vonHand {
		vergeben[Zelle{z.ClassID, z.SubjectID}] = true
	}
	jeZelle := map[Zelle][]domain.Wish{}
	for _, w := range wuensche {
		zelle := Zelle{w.ClassID, w.SubjectID}
		jeZelle[zelle] = append(jeZelle[zelle], w)
	}
	var offen []*offeneZelle
	for _, fach := range m.Subjects {
		for _, klasse := range m.Classes {
			zelle := Zelle{klasse.ID, fach.ID}
			if vergeben[zelle] || (tafel[zelle] == 0 && len(jeZelle[zelle]) == 0) {
				continue
			}
			offen = append(offen, &offeneZelle{Zelle: zelle, stunden: float64(tafel[zelle]), wuensche: jeZelle[zelle]})
		}
	}
	return offen
}

func ergebnis(zellen []*offeneZelle) domain.Vorschlag {
	v := domain.Vorschlag{Zuteilungen: []domain.Zuteilung{}, Konflikte: []domain.OffeneZelle{}, Voll: []domain.OffeneZelle{}, Luecken: []domain.OffeneZelle{}}
	for _, z := range zellen {
		switch {
		case z.bekommt != nil:
			v.Zuteilungen = append(v.Zuteilungen, domain.Zuteilung{SchoolYear: z.bekommt.SchoolYear, ClassID: z.ClassID, SubjectID: z.SubjectID,
				UserID: z.bekommt.UserID, UserKuerzel: z.bekommt.UserKuerzel, Herkunft: domain.HerkunftVorschlag})
		case z.konflikt != nil:
			v.Konflikte = append(v.Konflikte, z.mit(z.konflikt))
		case len(z.wuensche) > 0:
			v.Voll = append(v.Voll, z.mit(z.wuensche))
		default:
			v.Luecken = append(v.Luecken, z.mit(nil))
		}
	}
	return v
}

func (z *offeneZelle) mit(wuensche []domain.Wish) domain.OffeneZelle {
	kuerzel := make([]string, len(wuensche))
	for i, w := range wuensche {
		kuerzel[i] = w.UserKuerzel
	}
	slices.Sort(kuerzel)
	return domain.OffeneZelle{ClassID: z.ClassID, SubjectID: z.SubjectID, Kuerzel: kuerzel}
}
