import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { ohneKommentare, relPfad, sammleQuelldateien } from './hygiene-quellen';

// Keine Browser-Dialoge: alert, confirm und prompt sehen in jedem Browser anders aus, halten
// die Seite an und passen nicht zu Material 3 (docs/ERLEDIGT.md, Schritt 3). Stattdessen:
//
//   - Ja/Nein-Frage:  await bestaetigen({ titel, bestaetigen })  aus #lib/state/bestaetigenState.svelte.ts
//   - Meldung:        toastState.addToast(text, art)              → Snackbar
//   - Eingabefehler:  Fehlerzustand am Feld (Beispiel: freigabe/AntwortFormular.svelte)
//
// Am 09.11.2026 auf null gebracht, deshalb ohne Bestand: Jeder Fund ist rot.
const BROWSERDIALOG = /(?<![\w.$])(?:window\.)?(?:alert|confirm|prompt)\s*\(/g;

function funde(quelle: string): string[] {
    return [...ohneKommentare(quelle).matchAll(BROWSERDIALOG)].map((m) => m[0]);
}

describe('Keine Browser-Dialoge (alert, confirm, prompt)', () => {
    it('erkennt die Aufrufe und nur sie', () => {
        expect(funde('if (!confirm("Löschen?")) return;')).toHaveLength(1);
        expect(funde("window.alert('x'); prompt('Name?');")).toHaveLength(2);
        expect(funde('onconfirm(); card.handleStartConfirm(); dialog.confirm();\n// alert(1)')).toEqual([]);
    });

    it('findet die Quelldateien – sonst wäre das Gate wertlos grün', () => {
        expect(sammleQuelldateien().length).toBeGreaterThan(230);
    });

    it('ruft nirgends alert, confirm oder prompt auf', () => {
        const gefunden = sammleQuelldateien().flatMap((datei) =>
            funde(readFileSync(datei, 'utf8')).map((f) => `${relPfad(datei)}: ${f}`)
        );
        expect(gefunden, 'Statt Browser-Dialog: bestaetigen(), toastState.addToast() oder ein Fehler am Feld.').toEqual([]);
    });
});
