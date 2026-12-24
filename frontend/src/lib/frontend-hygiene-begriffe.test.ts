// Ratsche: Die Oberfläche und die Kommentare benutzen die Wörter aus docs/OFFEN.md („Begriffe“).
// Zwei Wörter für dieselbe Sache lassen Lehrkräfte raten, ob es zwei Sachen sind. Null erlaubt.
import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { relPfad, sammleQuelldateien } from './hygiene-quellen';

/** Altes Wort und was stattdessen gilt. */
const ERSETZT: [RegExp, string][] = [
    [/Utopi[ae]/i, 'Vorschlag'],
    [/Fakultät|Lehrbefähigung|Fachqualifikation/i, 'Fächer'],
    [/Zuweisung|zugewiesen/i, 'Zuteilung, zugeteilt'],
    [/Wunschzettel|Fächerw[uü]nsch|Fachw[uü]nsch/i, 'Einsatzwünsche'],
    [/Planungsphase/i, 'Abfrage'],
    [/Lehrer-?Dock/i, 'Lehrkräfte-Leiste'],
    [/Klassen-Setup|Rollover/i, 'Klassen, Klassen fortschreiben'],
    [/Zen-?Modus/i, 'Vollbild'],
    [/Genehmiger\b|Zusatz-Genehmigung/i, 'Stelle'],
    [/Rückmeldung/i, 'Antwort (einer Stelle)'],
    [/Freigaben verwalten/i, 'Stellen beteiligen'],
    [/zum Dashboard|im Dashboard|Kachelansicht/i, 'Anträge'],
    [/kalenderrelevant|Ausflüge und Veranstaltungen/i, 'Schultermin'],
];

const funde = (text: string) => ERSETZT.filter(([alt]) => alt.test(text)).map(([alt, neu]) => `${text.match(alt)?.[0]} → ${neu}`);

describe('Begriffe: ein Wort je Sache', () => {
    it('erkennt die alten Wörter und lässt die neuen durch', () => {
        expect(funde('Sichere Zuweisungen (Utopie)')).toHaveLength(2);
        expect(funde('Zum Dashboard')).toEqual(['Zum Dashboard → Anträge']);
        expect(funde('Zuteilung, Vorschlag, Fächer, Einsatzwünsche, dashboardHandlers')).toEqual([]);
    });

    it('stehen nirgends in der Oberfläche', () => {
        const alle = sammleQuelldateien().flatMap((d) => funde(readFileSync(d, 'utf8')).map((f) => `${relPfad(d)}: ${f}`));
        expect(alle, 'Bitte das Wort aus docs/OFFEN.md, Abschnitt „Begriffe“, verwenden.').toEqual([]);
    });
});
