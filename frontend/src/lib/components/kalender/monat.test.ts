import { describe, expect, it } from "vitest";
import { monatAus, monatsname, tagesname, verschoben, wochen } from "./monat";

describe("Monatskalender", () => {
    it("füllt die Wochen von Montag bis Sonntag", () => {
        const dezember = wochen("2026-12", "2026-12-24"); // der 1. ist ein Dienstag
        expect(dezember).toHaveLength(5);
        expect(dezember[0].map((t) => t.iso)).toEqual([
            "2026-11-30", "2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04", "2026-12-05", "2026-12-06",
        ]);
        expect(dezember[0][0]).toMatchObject({ tag: 30, imMonat: false });
        expect(dezember[4][6]).toMatchObject({ iso: "2027-01-03", imMonat: false });
        expect(dezember.flat().filter((t) => t.heute).map((t) => t.iso)).toEqual(["2026-12-24"]);
    });

    it("nimmt so viele Wochen, wie der Monat braucht", () => {
        expect(wochen("2027-02")).toHaveLength(4); // 28 Tage ab einem Montag
        expect(wochen("2027-05")).toHaveLength(6); // 31 Tage ab einem Samstag
        expect(wochen("2028-02").flat().filter((t) => t.imMonat)).toHaveLength(29);
    });

    it("blättert über den Jahreswechsel und liest den Monat aus der Adresse", () => {
        expect(verschoben("2026-12", 1)).toBe("2027-01");
        expect(verschoben("2027-01", -1)).toBe("2026-12");
        expect(monatAus("2027-03", "2026-12-24")).toBe("2027-03");
        expect(monatAus("2027-13", "2026-12-24")).toBe("2026-12");
        expect(monatAus(null, "2026-12-24")).toBe("2026-12");
    });

    it("nennt Monat und Tag", () => {
        expect(monatsname("2026-12")).toBe("Dezember 2026");
        expect(tagesname("2026-12-24")).toBe("Donnerstag, 24. Dezember 2026");
    });
});
