import { describe, it, expect } from 'vitest';
import { relPfad, sammleQuelldateien, vergleicheMitBestand, zeilenVon } from './hygiene-quellen';

// Ratsche auf die Hausregel „höchstens 200 Zeilen je Frontend-Datei" (docs/OFFEN.md,
// Entscheidung vom 09.11.2026), übernommen aus der Bibliothek. Komponenten und Module,
// Tests nicht. Eine Datei soll so fokussiert sein, dass ein Mensch weiß, wo etwas steht.
//
//   - Eine neue Datei über 200 Zeilen ist rot: aufteilen (Teilkomponente, {#snippet},
//     ein Modul je Sache), nicht die Grenze verschieben.
//   - Eine Datei aus dem Bestand, die weiter wächst, ist rot; der Bestand ist kein Freibrief.
//   - Wer eine Datei unter 200 bringt oder verkleinert, trägt sie aus bzw. zieht die Zahl nach.
const GRENZE = 200;
const BESTAND: Record<string, number> = {
};

describe('Dateigröße: höchstens 200 Zeilen je Komponente und Modul', () => {
    // Erzeugte Dateien (api.gen.ts, aus den Go-Typen) liest und teilt niemand von Hand.
    const dateien = sammleQuelldateien().filter((d) => !d.endsWith('.gen.ts'));
    const aktuell = new Map(dateien.map((d) => [relPfad(d), zeilenVon(d)]));
    const ergebnis = vergleicheMitBestand(aktuell, BESTAND, GRENZE);

    it('findet die Quelldateien – sonst wäre das Gate wertlos grün', () => {
        expect(dateien.filter((d) => d.endsWith('.svelte')).length).toBeGreaterThan(150);
        expect(dateien.filter((d) => d.endsWith('.ts')).length).toBeGreaterThan(80);
    });

    it('kennt keine neue Datei über 200 Zeilen', () => {
        expect(ergebnis.neu, 'Neue Datei über 200 Zeilen – bitte aufteilen.').toEqual([]);
    });

    it('lässt keine Datei aus dem Bestand weiter wachsen', () => {
        expect(ergebnis.gewachsen, 'Eine geduldete Datei ist weiter gewachsen.').toEqual([]);
    });

    it('führt nichts, was es nicht mehr gibt oder inzwischen kleiner ist', () => {
        expect(ergebnis.ueberholt, 'Bestand nachziehen: austragen oder die Zahl senken.').toEqual([]);
    });
});
