import { describe, it, expect } from 'vitest';
import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { ohneKommentare, relPfad, sammleQuelldateien, srcRoot } from './hygiene-quellen';

// Keine toten Dateien: Jede Komponente und jedes Modul unter src/ ist von einer Seite oder einem
// Hook aus über Importe erreichbar, das Gegenstück zum Gate deadcode-gate.sh im Backend. Eine
// Datei, die nur noch Tests einbinden, zählt als tot: Ihr Test prüft Code, den niemand ausführt.
// Am 22.11.2026 auf null gebracht (docs/ERLEDIGT.md, Schritt 9), deshalb ohne Bestand.

// Keine Seite braucht sie, tot ist sie trotzdem nicht: die gemeinsame Suche der Hygiene-Tests.
const AUSNAHMEN = ['src/lib/hygiene-quellen.ts'];

// Farben von Tailwind, für die icons.css eine Regel mitbringt, auch wenn sie gerade niemand benutzt.
const TAILWIND = ['bg-success', 'bg-warning'];

const IMPORT = /(?:import|export)[^'"]*?from\s*['"]([^'"]+)['"]|import\s*\(\s*['"]([^'"]+)['"]\s*\)|import\s+['"]([^'"]+)['"]/g;

/** Der Pfad hinter einem Import aus #lib oder relativ; Pakete und $app zählen nicht. */
function aufloesen(von: string, ziel: string): string | null {
    let basis: string | null = null;
    if (ziel.startsWith('#lib')) basis = join(srcRoot, 'lib', ziel.slice(4));
    else if (ziel.startsWith('.')) basis = resolve(dirname(von), ziel);
    if (!basis) return null;
    const kandidaten = [basis, `${basis}.ts`, `${basis}.svelte`, basis.replace(/\.js$/, '.ts'), join(basis, 'index.ts')];
    return kandidaten.find((k) => existsSync(k) && statSync(k).isFile()) ?? null;
}

/** Alle Dateien, die von den Seiten, Layouts und Hooks aus über Importe erreichbar sind. */
function erreichbar(dateien: string[]): Set<string> {
    const stapel = dateien.filter((p) => /\/routes\/(.*\/)?\+[a-z.]+\.(svelte|ts)$/.test(p) || /\/hooks\.(client|server)\.ts$/.test(p));
    const gesehen = new Set<string>();
    while (stapel.length) {
        const p = stapel.pop() as string;
        if (gesehen.has(p)) continue;
        gesehen.add(p);
        for (const m of readFileSync(p, 'utf8').matchAll(IMPORT)) {
            const ziel = aufloesen(p, m[1] ?? m[2] ?? m[3]);
            if (ziel && !gesehen.has(ziel)) stapel.push(ziel);
        }
    }
    return gesehen;
}

describe('Kein toter Stil im Frontend', () => {
    it('benutzt jede Klasse aus den eigenen Stylesheets', () => {
        const stile = ['app.css', ...readdirSync(join(srcRoot, 'styles')).filter((n) => n.endsWith('.css')).map((n) => join('styles', n))];
        const klassen = stile.flatMap((datei) => {
            const css = ohneKommentare(readFileSync(join(srcRoot, datei), 'utf8')).replace(/url\([^)]*\)/g, '');
            return [...css.matchAll(/\.([a-z][\w-]*)/gi)].map((m) => m[1]);
        });
        expect(klassen.length, 'die Suche greift ins Leere').toBeGreaterThan(50);
        const quelle = [...sammleQuelldateien(), join(srcRoot, 'app.html')].map((p) => ohneKommentare(readFileSync(p, 'utf8'))).join('\n');
        const tot = [...new Set(klassen)].filter((k) => !new RegExp(`(?<![\\w-])${k}(?![\\w-])`).test(quelle));
        expect(tot.filter((k) => !TAILWIND.includes(k)), 'In keiner Komponente benutzt: löschen').toEqual([]);
    });
});

describe('Keine toten Dateien im Frontend', () => {
    it('erreicht jede Komponente und jedes Modul von einer Seite aus', () => {
        const dateien = sammleQuelldateien().filter((p) => !relPfad(p).startsWith('src/test/'));
        const gesehen = erreichbar(dateien);
        expect(gesehen.size, 'die Suche greift ins Leere').toBeGreaterThan(200);
        const tot = dateien
            .filter((p) => !gesehen.has(p))
            .map(relPfad)
            .filter((p) => !AUSNAHMEN.includes(p));
        expect(tot, 'Von keiner Seite erreichbar: löschen oder dort einbinden, wo es gebraucht wird').toEqual([]);
    });
});
