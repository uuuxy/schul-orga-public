import { describe, expect, it } from "vitest";
import { fach, klasse } from "../../../test/planung";
import { kursspalten } from "./kursspalten";

const oberstufe = (id: number, name: string) => klasse(id, name, 12, "Oberstufe");
const [d, tut] = [fach("D"), fach("TUT")];

describe("kursspalten", () => {
    it("stellt die Tutorien unter die Grundkurse", () => {
        const klassen = [klasse(1, "5g1", 5), oberstufe(2, "12GK1"), oberstufe(3, "12LK1"), oberstufe(4, "12T1"), oberstufe(5, "12T2")];
        const stunden: Record<string, number> = { "2-D": 4, "4-TUT": 1, "5-TUT": 1 };
        const stundenIn = (k: number, f: string) => stunden[`${k}-${f}`] ?? 0;
        const { spalten, spalteVon, klasseIn } = kursspalten(klassen, stundenIn);
        // Das zweite Tutorium behält seine Spalte: So viele Grundkurse gibt es nicht.
        expect(spalten.map((k) => k.name)).toEqual(["5g1", "12GK1", "12LK1", "12T2"]);
        expect(spalteVon(klassen[3]).name).toBe("12GK1");
        expect(klasseIn(klassen[1], tut).name).toBe("12T1");
        expect(klasseIn(klassen[1], d).name).toBe("12GK1");
        expect(klasseIn(klassen[4], tut).name).toBe("12T2");
    });

    it("lässt die E-Phase, wie sie ist: Dort ist ET1 schon die Spalte jedes Fachs", () => {
        const klassen = [oberstufe(1, "ET1"), oberstufe(2, "ET2")];
        expect(kursspalten(klassen, () => 3).spalten).toEqual(klassen);
    });
});
