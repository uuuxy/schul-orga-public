import { describe, expect, it } from "vitest";
import { mitStunden, offenText, stundenzellen, summen } from "./offeneStunden";
import { fach, klasse } from "../../../test/planung";

const klassen = [klasse(1, "5g1", 5), klasse(2, "5g2", 5), klasse(3, "8g1", 8)];
const [d, ch, gtab] = [fach("D"), fach("CH"), fach("GTAB")];
// Deutsch: in Jahrgang 5 fünf Stunden, in Jahrgang 8 vier. Chemie erst ab 8. Ganztag nirgends.
const tafel: Record<string, number> = { "1-D": 5, "2-D": 5, "3-D": 4, "3-CH": 2 };
const stundenIn = (k: number, f: string) => tafel[`${k}-${f}`] ?? 0;

describe("offene Stunden", () => {
    const zellen = stundenzellen(klassen, [d, ch, gtab], stundenIn, (k, f) => k === 1 && f === "D");

    it("zählt je Fach und je Klasse, was noch niemand hat", () => {
        expect(summen(zellen, (z) => z.fach.id)).toEqual({ D: { gesamt: 14, offen: 9 }, CH: { gesamt: 2, offen: 2 } });
        expect(summen(zellen, (z) => z.klasse.id)).toEqual({ 1: { gesamt: 5, offen: 0 }, 2: { gesamt: 5, offen: 5 }, 3: { gesamt: 6, offen: 6 } });
    });

    it("hält die Jahrgänge auseinander: Ein Fach hat nicht überall gleich viele Stunden", () => {
        const jeJahrgang = summen(zellen, (z) => `${z.fach.id}-${z.klasse.grade_level}`);
        expect(jeJahrgang["D-5"]).toEqual({ gesamt: 10, offen: 5 });
        expect(jeJahrgang["D-8"]).toEqual({ gesamt: 4, offen: 4 });
        expect(jeJahrgang["CH-5"]).toBeUndefined();
    });

    it("sagt, was offen ist, mit deutschem Tausenderpunkt", () => {
        expect(offenText({ gesamt: 2380, offen: 2375 })).toBe("2.375 Std. offen");
        expect(offenText({ gesamt: 5, offen: 0 })).toBe("alles verteilt");
        expect(offenText(undefined)).toBe("ohne Stunden");
    });
});

describe("Zeilen und Spalten der Matrix", () => {
    const nichts = () => false;

    it("zeigt nur Fächer, die in den sichtbaren Klassen Stunden haben, und nur Klassen, die eines davon haben", () => {
        expect(mitStunden(klassen, [d, ch, gtab], stundenIn, nichts)).toEqual({ klassen, faecher: [d, ch] });
        expect(mitStunden(klassen.slice(0, 2), [d, ch, gtab], stundenIn, nichts).faecher).toEqual([d]);
        expect(mitStunden(klassen, [ch], stundenIn, nichts)).toEqual({ klassen: [klassen[2]], faecher: [ch] });
        expect(mitStunden(klassen, [gtab], stundenIn, nichts)).toEqual({ klassen: [], faecher: [] });
    });

    it("behält eine Zelle ohne Stunden, in der schon etwas steht", () => {
        const eintrag = (k: number, f: string) => k === 2 && f === "GTAB";
        expect(mitStunden(klassen, [gtab], stundenIn, eintrag)).toEqual({ klassen: [klassen[1]], faecher: [gtab] });
        // Ein Eintrag in einer Klasse, die der Filter ausblendet, zählt nicht.
        expect(mitStunden([klassen[0]], [d, gtab], stundenIn, eintrag).faecher).toEqual([d]);
    });
});
