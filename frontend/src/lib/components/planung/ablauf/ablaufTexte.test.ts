import { describe, expect, it } from "vitest";
import type { Ablauf } from "#lib/models/api.gen.ts";
import { lehrkraft } from "../../../../test/planung";
import {
    abfrageStand, abgabenStand, cockpitStand, empfaengerText, faecherStand, fortschreibenStand, fristTag, fristText, klassenStand,
    kursanzahl, kursText, veroeffentlichungStand
} from "./ablaufTexte";

const ablauf = (mehr: Partial<Ablauf> = {}): Ablauf => ({
    school_year: "27/28", klassen: 0, kurse: 0, lehrkraefte: [], abfrage: { school_year: "27/28", laeuft: false, frist: null },
    stunden_bedarf: 0, stunden_verteilt: 0, zuteilungen: 0, veroeffentlicht_am: null, folgejahr: "28/29", folgejahr_klassen: 0, ...mehr
});

describe("Stand der Planungsschritte", () => {
    it("sagt in einem leeren Jahr, womit es losgeht", () => {
        const leer = ablauf();
        expect(klassenStand(leer)).toEqual({ zustand: "offen", text: "Noch keine Klassen. Ohne sie bleibt das Cockpit leer." });
        expect(abfrageStand(leer)).toEqual({ zustand: "offen", text: "Noch nicht gestartet" });
        expect(cockpitStand(leer)).toEqual({ zustand: "offen", text: "Zuerst die Klassen anlegen" });
        expect(veroeffentlichungStand(leer).zustand).toBe("offen");
        expect(fortschreibenStand(leer).text).toBe("Für 28/29 gibt es noch keine Klassen");
        // Ohne Lehrkräfte ist niemand fertig.
        expect(abgabenStand(leer).zustand).toBe("offen");
    });

    it("nennt den Fortschritt in Zahlen", () => {
        const mitten = ablauf({
            klassen: 62, kurse: 140, stunden_bedarf: 1845, stunden_verteilt: 312,
            lehrkraefte: [lehrkraft("FLA", { faecher: ["M", "PH"], abgegeben_am: "2027-01-05T10:00:00Z" }), lehrkraft("WEB", { faecher: ["D"] }), lehrkraft("KLE")]
        });
        expect(klassenStand(mitten)).toEqual({ zustand: "fertig", text: "62 Klassen und 140 Kurse mit 1.845 Stunden in der Woche" });
        expect(faecherStand(mitten)).toEqual({ zustand: "laeuft", text: "Bei 2 von 3 Lehrkräften sind Fächer eingetragen" });
        expect(abgabenStand(mitten)).toEqual({ zustand: "laeuft", text: "1 von 3 Lehrkräften haben abgegeben" });
        expect(cockpitStand(mitten)).toEqual({ zustand: "laeuft", text: "312 von 1.845 Stunden verteilt" });
    });

    it("sagt, ob die Oberstufe oder die Klassen noch fehlen", () => {
        expect(klassenStand(ablauf({ klassen: 62, stunden_bedarf: 1845 }))).toEqual({ zustand: "laeuft", text: "62 Klassen mit 1.845 Stunden in der Woche. Die Oberstufe hat noch keine Kurse." });
        expect(klassenStand(ablauf({ kurse: 1, stunden_bedarf: 4 }))).toEqual({ zustand: "laeuft", text: "1 Kurs mit 4 Stunden in der Woche. Klassen gibt es noch keine." });
    });

    it("zählt die Kurse eines Jahrgangs, Leistungskurse eingerechnet", () => {
        const fach = (kurse: number, leistungskurse: number) => ({ subject_id: "D", fach: "Deutsch", kurse, leistungskurse, stunden: 4 });
        const q1 = { jahrgang: 12, kurse: [fach(6, 2), fach(0, 1), fach(0, 0)] };
        expect(kursanzahl(q1)).toBe(9);
        expect(kursText(q1)).toBe("Kurse in 2 Fächern");
        expect(kursText({ jahrgang: 12, kurse: [fach(0, 0)] })).toBe("Noch keine Kurse");
    });

    it("unterscheidet laufende, abgelaufene und vorzeitig beendete Abfragen", () => {
        const jetzt = new Date("2027-01-20T12:00:00");
        const mit = (laeuft: boolean, frist: string) => abfrageStand(ablauf({ abfrage: { school_year: "27/28", laeuft, frist } }), jetzt);
        expect(mit(true, "2027-01-31T23:59:59").zustand).toBe("laeuft");
        expect(mit(false, "2027-01-15T23:59:59")).toEqual({ zustand: "fertig", text: "Beendet seit 15. Januar 2027" });
        expect(mit(false, "2027-01-31T23:59:59")).toEqual({ zustand: "fertig", text: "Vor der Frist beendet" });
    });

    it("rechnet die Frist in Kalendertagen", () => {
        const abends = new Date("2027-01-20T23:00:00");
        expect(fristText("2027-01-31T23:59:59", abends)).toBe("31. Januar 2027, noch 11 Tage");
        expect(fristText("2027-01-21T23:59:59", abends)).toBe("21. Januar 2027, noch 1 Tag");
        expect(fristText("2027-01-20T23:59:59", abends)).toBe("20. Januar 2027, endet heute");
        expect(fristTag("2027-01-20T23:59:59")).toBe("2027-01-20");
    });

    it("ist fertig, wenn alles verteilt, veröffentlicht und fortgeschrieben ist", () => {
        const fertig = ablauf({ stunden_bedarf: 10, stunden_verteilt: 10, veroeffentlicht_am: "2027-05-03T09:05:00", folgejahr_klassen: 1 });
        expect(cockpitStand(fertig).zustand).toBe("fertig");
        expect(veroeffentlichungStand(fertig)).toEqual({ zustand: "fertig", text: "Seit 3. Mai 2027 um 09:05 sehen alle Lehrkräfte ihre Zuteilungen" });
        expect(fortschreibenStand(fertig)).toEqual({ zustand: "fertig", text: "28/29 hat 1 Klasse" });
    });
});

describe("Empfänger einer Mail", () => {
    it("nennt auch, wer keine bekommt", () => {
        expect(empfaengerText([lehrkraft("FLA"), lehrkraft("WEB")])).toBe("Geht an 2 Lehrkräfte.");
        expect(empfaengerText([lehrkraft("FLA"), lehrkraft("WEB", { email: "" })])).toBe("Geht an 1 Lehrkraft. 1 ohne E-Mail-Adresse bekommt keine.");
    });
});
