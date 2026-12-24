import { describe, it, expect } from 'vitest';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { ohneKommentare, relPfad, sammleQuelldateien, srcRoot } from './hygiene-quellen';

// Farben kommen aus den M3-Rollen (styles/theme.css), nicht aus der Tailwind-Palette und nicht als
// Weiß oder Schwarz: Nur dann ist ein Farbwechsel eine Zeile und der Dunkelmodus vollständig.
// Übernommen aus der Bibliothek (docs/ERLEDIGT.md, Schritt 2b). Am 24.12.2026 auf null gebracht, deshalb
// ohne Bestand: Jeder Fund ist rot. Dazu muss jede Schrift auf ihren Flächen lesbar sein (Kontrast).
//
// BLINDHEIT: Nur literale Klassen. Zusammengesetzte Klassen (`'bg-' + farbe`), style-Attribute,
// .css-Dateien und SVG-Attribute (`fill="#…"`) sieht der Test nicht.
const FAMILIE =
    'bg|text|border(?:-[trblxyse])?|ring|from|to|via|fill|stroke|divide|outline|decoration|accent|caret|shadow';
const PALETTE = new RegExp(
    `\\b(?:${FAMILIE})-(?:slate|gray|zinc|neutral|stone|blue|indigo|violet|purple|rose|red|green|emerald|amber|yellow|orange|teal|cyan|sky|pink|fuchsia|lime)-\\d{2,3}\\b`,
    'g'
);
const WEISS_SCHWARZ = new RegExp(`(?<![\\w-])(?:${FAMILIE})-(?:white|black)(?![\\w-])`, 'g');
// Eine Klasse, die wie eine Rolle heißt. Was dahinter steht, muss das Theme kennen.
const ROLLENKLASSE = new RegExp(
    `(?<![\\w-])(?:${FAMILIE}|ring-offset|placeholder)-((?:on-)?(?:primary|secondary|tertiary|error|success|warning|surface|outline|inverse|scrim|background)[a-z0-9-]*)`,
    'g'
);

const theme = readFileSync(join(srcRoot, 'styles', 'theme.css'), 'utf8');

function bekannteRollen(): Set<string> {
    return new Set([...theme.matchAll(/^\s*--color-([a-z0-9-]+):/gm)].map((m) => m[1]));
}

/** Der Wert einer Rolle, hell oder dunkel („primary“ oder „primary-dark“). */
function farbe(rolle: string): string {
    const wert = theme.match(new RegExp(`--color-${rolle}:\\s*(#[0-9a-f]{6})`, 'i'))?.[1];
    if (!wert) throw new Error(`Die Rolle ${rolle} hat keinen Farbwert.`);
    return wert;
}

/** Kontrast nach WCAG 2.2, 1 bis 21. */
function kontrast(a: string, b: string): number {
    const helligkeit = (hex: string) => {
        const [r, g, bl] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255).map((x) => (x <= 0.03928 ? x / 12.92 : ((x + 0.055) / 1.055) ** 2.4));
        return 0.2126 * r + 0.7152 * g + 0.0722 * bl;
    };
    const [hell, dunkel] = [helligkeit(a), helligkeit(b)].sort((x, y) => y - x);
    return (hell + 0.05) / (dunkel + 0.05);
}

const zaehle = (muster: RegExp, text: string) => (text.match(muster) ?? []).length;

describe('Farb-Hygiene: M3-Rollen statt Tailwind-Palette', () => {
    const dateien = sammleQuelldateien();

    it('erkennt die Formen, die es finden soll, und lässt Rollen durch', () => {
        expect(zaehle(PALETTE, 'bg-slate-100 hover:text-blue-600 border-l-amber-500')).toBe(3);
        expect(zaehle(PALETTE, 'bg-surface text-on-surface-variant border-outline-variant')).toBe(0);
        expect(zaehle(WEISS_SCHWARZ, 'bg-white text-black/80 from-black/20 ring-white')).toBe(4);
        expect(zaehle(WEISS_SCHWARZ, 'whitespace-nowrap font-black text-on-primary')).toBe(0);
        expect(bekannteRollen().has('on-surface-variant')).toBe(true);
        expect(dateien.length, 'Der Sammler findet kaum Quelldateien').toBeGreaterThan(200);
    });

    it('nimmt nirgends eine Palettenfarbe, Weiß oder Schwarz', () => {
        const gefunden = dateien.flatMap((datei) => {
            const quelle = readFileSync(datei, 'utf8');
            return [PALETTE, WEISS_SCHWARZ].flatMap((muster) => quelle.match(muster) ?? []).map((f) => `${relPfad(datei)}: ${f}`);
        });
        expect(gefunden, 'Farben gehören in die M3-Rollen (bg-surface, text-on-surface-variant, bg-primary …).').toEqual([]);
    });

    it('benutzt keine Rolle, die das Theme nicht definiert (sie färbt stumm nichts)', () => {
        const bekannt = bekannteRollen();
        const funde: string[] = [];
        for (const d of dateien) {
            for (const m of ohneKommentare(readFileSync(d, 'utf8')).matchAll(ROLLENKLASSE)) {
                if (!bekannt.has(m[1])) funde.push(`${relPfad(d)}: ${m[0]}`);
            }
        }
        expect([...new Set(funde)]).toEqual([]);
    });

    // Wo eine Schriftfarbe vorkommt: Rolle → Flächen. 4,5:1 verlangt WCAG 2.2 für normale Schrift.
    const paare: Record<string, string[]> = {
        'on-surface': ['surface', 'surface-container', 'surface-container-high', 'surface-container-highest'],
        'on-surface-variant': ['surface', 'surface-container', 'surface-container-high', 'surface-container-highest'],
        primary: ['surface', 'surface-container', 'surface-container-high', 'surface-container-highest'],
        error: ['surface', 'surface-container', 'surface-container-high'],
        'on-primary': ['primary', 'primary-hover'],
        'on-error': ['error'],
        ...Object.fromEntries(['primary', 'secondary', 'tertiary', 'error', 'success', 'warning'].map((r) => [`on-${r}-container`, [`${r}-container`]]))
    };
    it.each(['', '-dark'])('ist lesbar: Schrift auf ihren Flächen hat mindestens 4,5:1 (Schema „%s“)', (schema) => {
        const zuSchwach = Object.entries(paare).flatMap(([schrift, flaechen]) =>
            flaechen
                .map((f) => ({ paar: `${schrift} auf ${f}`, wert: kontrast(farbe(schrift + schema), farbe(f + schema)) }))
                .filter((x) => x.wert < 4.5)
                .map((x) => `${x.paar}: ${x.wert.toFixed(2)}`)
        );
        expect(zuSchwach).toEqual([]);
    });
});
