import { describe, it, expect } from 'vitest';
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { parse as svelteParse } from 'svelte/compiler';
import { ohneKommentare, relPfad, sammleQuelldateien, srcRoot } from './hygiene-quellen';
import { ICON_NAMEN } from './components/ui/iconNamen';

// Symbole kommen aus ui/Icon: Googles Material Symbols, M3 (Styles, Icons): „Use the Material
// Symbols variable font to enable dynamic styling in product“. Eine Stelle für Schrift, Stil,
// Größe und Füllung; ein zweiter Weg (ein Paket, ein Pfad von Hand, Emoji) zeichnet mit anderer
// Strichstärke und altert für sich. Übernommen aus der Bibliothek; am 22.11.2026 auf null
// gebracht (docs/ERLEDIGT.md, Schritt 9), deshalb ohne Bestand: Jeder Fund ist rot.
const SVG = /<svg[\s>]/;

// Ein Emoji ist ein Zeichen, das von sich aus bunt dargestellt wird (Emoji_Presentation), oder ein
// Piktogramm, das per Variationsselektor U+FE0F ausdrücklich als Emoji angefordert wird. ✓, ✕ und →
// sind Schriftzeichen und bleiben erlaubt (dieselbe Regel wie in der Bibliothek).
const EMOJI = /\p{Emoji_Presentation}|\p{Extended_Pictographic}️/u;

const ICON_DATEI = 'src/lib/components/ui/Icon.svelte';
const SCHRIFT = join(srcRoot, 'styles/schriften/material-symbols-outlined');
// Loser Wert, der ein Symbol nennt: { icon: 'delete' }, icon="delete".
const LOSER_WERT = /\bicon\s*[:=]\s*\{?\s*['"]([a-z0-9_]+)['"]/g;
const ICON_TAG = /<Icon\b[^>]*?\bname="([^"]+)"/g;

function quellen(): [string, string][] {
    return sammleQuelldateien().map((f) => [relPfad(f), readFileSync(f, 'utf8')]);
}

describe('Symbole', () => {
    it('zeichnet keine Symbole von Hand', () => {
        const betroffen = quellen()
            .filter(([, q]) => SVG.test(q))
            .map(([f]) => f);
        expect(betroffen, 'Handgezeichnete Symbole, stattdessen ui/Icon').toEqual([]);
    });

    it('zeigt keine Emoji', () => {
        expect(EMOJI.test('⚠️ Achtung'), 'erkennt ein Emoji').toBe(true);
        expect(EMOJI.test('✓ erledigt, ✕ schließen, → weiter'), 'lässt Schriftzeichen stehen').toBe(false);
        const betroffen = quellen()
            .filter(([, q]) => EMOJI.test(q))
            .map(([f]) => f);
        expect(betroffen, 'Emoji im Quelltext, stattdessen ui/Icon oder ein Wort').toEqual([]);
    });

    it('hat einen Weg zum Symbol: kein Paket, die Schrift nur in styles/icons.css', () => {
        const funde: string[] = [];
        for (const [f, q] of quellen()) {
            const code = ohneKommentare(q);
            if (/from\s*['"][^'"]*(?:@iconify|lucide|heroicons|tabler|phosphor|material-symbols)/.test(code))
                funde.push(`${f}: Symbol-Paket`);
            if (/Material Symbols/.test(code)) funde.push(`${f}: Schrift außerhalb von icons.css`);
            if (f !== ICON_DATEI && /data-icon\b|class="icon[\s"]/.test(code)) funde.push(`${f}: Symbol von Hand statt ui/Icon`);
        }
        expect(funde).toEqual([]);
    });

    it('holt die Schrift mit genau der Namensliste', () => {
        expect([...ICON_NAMEN], 'iconNamen.ts sortiert und ohne Doppel').toEqual([...new Set(ICON_NAMEN)].sort());
        expect(existsSync(`${SCHRIFT}.woff2`)).toBe(true);
        const geholt = readFileSync(`${SCHRIFT}.namen.txt`, 'utf8').split('\n').filter(Boolean);
        expect(geholt, 'Die Schrift passt nicht zur Liste: node scripts/iconschrift_holen.mjs laufen lassen').toEqual([
            ...ICON_NAMEN,
        ]);
    });

    it('nennt nur Symbole aus der Liste und jedes Symbol der Liste', () => {
        const bekannt = new Set<string>(ICON_NAMEN);
        const unbekannt: string[] = [];
        const genutzt = new Set<string>();
        let gelesen = 0;
        for (const [f, q] of quellen()) {
            const code = ohneKommentare(q);
            for (const [, name] of [...code.matchAll(ICON_TAG), ...code.matchAll(LOSER_WERT)]) {
                gelesen++;
                if (!bekannt.has(name)) unbekannt.push(`${f}: ${name}`);
            }
            if (f.endsWith('iconNamen.ts')) continue;
            for (const [, n] of code.matchAll(/['"]([a-z0-9_]+)['"]/g)) if (bekannt.has(n)) genutzt.add(n);
        }
        expect(gelesen, 'der Sammler greift ins Leere').toBeGreaterThan(100);
        expect(unbekannt, 'Unbekannte Symbole zeigen nur ein abgeschnittenes Wort: in iconNamen.ts').toEqual([]);
        expect(
            ICON_NAMEN.filter((n) => !genutzt.has(n)),
            'Symbole in der Liste, die keine Stelle nennt: aus iconNamen.ts nehmen, Schrift neu holen'
        ).toEqual([]);
    });

    // Eine Hülle fester Größe, die kleiner ist als ihr Symbol: Es ragt heraus und frisst den Abstand
    // zum Nachbarn, oder die Hülle schneidet es ab. Gelesen am Baum; die Größe des Symbols aus
    // groesse, sonst die Vorgabe von 20 px.
    it('steht in keiner Hülle, die kleiner ist als das Symbol', () => {
        const funde: string[] = [];
        let gesehen = 0;
        for (const [f, q] of quellen()) {
            if (!f.endsWith('.svelte') || !q.includes('<Icon')) continue;
            gehe(svelteParse(q, { modern: true }).fragment, [], (k, huelle) => {
                if (k.type !== 'Component' || k.name !== 'Icon') return;
                gesehen++;
                const px = iconGroesse(k);
                if (huelle?.type !== 'RegularElement' || !px) return;
                const klassen = festeKlassen(huelle);
                const masse = [...klassen.matchAll(/\s(?:size|w|h)-(\d+(?:\.\d+)?)(?=\s)/g)];
                if (masse.some(([, n]) => Number(n) * 4 < px))
                    funde.push(`${f}:${q.slice(0, k.start).split('\n').length}: ${px} px in „${klassen.trim()}“`);
            });
        }
        expect(gesehen, 'der Baum greift ins Leere').toBeGreaterThan(50);
        expect(funde, 'Hülle so groß wie das Symbol oder groesse passend wählen').toEqual([]);
    });
});

type AttributWert = { type: string; data?: string; expression?: { value?: unknown } };
type Attribut = { type: string; name: string; value: true | AttributWert | AttributWert[] };
type Knoten = { type: string; name?: string; start: number; attributes?: Attribut[] };

const TRAEGER = ['RegularElement', 'Component', 'SvelteElement', 'SnippetBlock'];

/** Läuft wie estree-walker durch alle Kindknoten und reicht jedem die nächste Hülle mit. */
function gehe(k: unknown, stapel: Knoten[], besuch: (k: Knoten, huelle: Knoten | undefined) => void): void {
    if (Array.isArray(k)) {
        for (const x of k) gehe(x, stapel, besuch);
        return;
    }
    if (!k || typeof k !== 'object' || typeof (k as Knoten).type !== 'string') return;
    const knoten = k as Knoten;
    besuch(knoten, stapel.at(-1));
    const traegt = TRAEGER.includes(knoten.type);
    if (traegt) stapel.push(knoten);
    for (const wert of Object.values(knoten)) if (wert && typeof wert === 'object') gehe(wert, stapel, besuch);
    if (traegt) stapel.pop();
}

function attribut(k: Knoten, name: string): Attribut | undefined {
    return k.attributes?.find((a) => a.type === 'Attribute' && a.name === name);
}

/** Die Größe eines Symbols in px; 0 für eins im Text (imText), das die Größe des Texts nimmt. */
function iconGroesse(k: Knoten): number {
    if (attribut(k, 'imText')) return 0;
    const g = attribut(k, 'groesse');
    if (!g) return 20;
    const teil = Array.isArray(g.value) ? g.value[0] : g.value;
    if (teil === true) return 0;
    return Number(teil?.expression?.value ?? teil?.data) || 0;
}

/** Die festen Teile des class-Attributs, ohne Ausdrücke. */
function festeKlassen(k: Knoten): string {
    const a = attribut(k, 'class');
    if (!a || a.value === true) return '';
    const teile = Array.isArray(a.value) ? a.value : [a.value];
    return ` ${teile.map((t) => (t.type === 'Text' ? t.data : ' ')).join('')} `;
}
