/**
 * hygiene-quellen.ts – Gemeinsame Quelldatei-Suche für die Hygiene-Ratschen
 * (frontend-hygiene-*.test.ts), übernommen aus der Bibliothek.
 *
 * Liegt bewusst NICHT in einer `.test.ts`: Bestandslisten stehen nur in den Tests, hier nur
 * die Logik. Eine Ratsche führt den heutigen Bestand als Liste, die nur schrumpfen darf;
 * alles Neue muss die Regel erfüllen (docs/ERLEDIGT.md, Schritt 2b).
 */
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { dirname, join, relative } from 'node:path';
import { fileURLToPath } from 'node:url';

const libDir = dirname(fileURLToPath(import.meta.url));
/** frontend/src */
export const srcRoot = join(libDir, '..');
const frontendRoot = join(srcRoot, '..');

/** Komponenten und Module (Svelte, TypeScript), ohne Tests und Typdeklarationen. */
export function sammleQuelldateien(ordner: string = srcRoot): string[] {
    const dateien: string[] = [];
    for (const eintrag of readdirSync(ordner)) {
        if (eintrag === 'node_modules') continue;
        const pfad = join(ordner, eintrag);
        if (statSync(pfad).isDirectory()) dateien.push(...sammleQuelldateien(pfad));
        else if (/\.(svelte|ts)$/.test(eintrag) && !/\.(test|d)\.ts$/.test(eintrag)) dateien.push(pfad);
    }
    return dateien;
}

/** Pfad relativ zu frontend/, z. B. `src/lib/components/ui/Zaehler.svelte`. */
export function relPfad(absolut: string): string {
    return relative(frontendRoot, absolut).split('\\').join('/');
}

/** Zeilen wie `wc -l`: Ein abschließender Zeilenumbruch erzeugt keine eigene Zeile. */
export function zeilenVon(absolut: string): number {
    const teile = readFileSync(absolut, 'utf8').split('\n');
    if (teile.at(-1) === '') teile.pop();
    return teile.length;
}

/**
 * Entfernt Kommentare (`<!-- -->`, `/* *\/` und `//` am Zeilenanfang), damit ein Beispiel im
 * Kommentar nicht als Fundstelle zählt. `//` mitten in der Zeile bleibt stehen (URLs).
 */
export function ohneKommentare(quelle: string): string {
    return quelle
        .replace(/<!--[\s\S]*?-->/g, '')
        .replace(/\/\*[\s\S]*?\*\//g, '')
        .replace(/^[ \t]*\/\/.*$/gm, '');
}

/**
 * Vergleicht gezählte Fundstellen je Datei mit dem Bestand einer Ratsche.
 * neu: Dateien außerhalb des Bestands mit Fundstellen. gewachsen: Bestand über seinem Wert.
 * ueberholt: Bestand, der kleiner oder sauber geworden ist und nachgezogen werden muss.
 */
export function vergleicheMitBestand(aktuell: Map<string, number>, bestand: Record<string, number>, grenze = 0) {
    const neu: string[] = [];
    const gewachsen: string[] = [];
    const ueberholt: string[] = [];
    for (const [pfad, wert] of aktuell) {
        if (wert > grenze && !(pfad in bestand)) neu.push(`${pfad} (${wert})`);
    }
    for (const [pfad, erlaubt] of Object.entries(bestand)) {
        const wert = aktuell.get(pfad);
        if (wert === undefined || wert <= grenze) ueberholt.push(`${pfad} (sauber oder entfernt)`);
        else if (wert > erlaubt) gewachsen.push(`${pfad}: ${erlaubt} → ${wert}`);
        else if (wert < erlaubt) ueberholt.push(`${pfad} (jetzt ${wert}, Bestand sagt ${erlaubt})`);
    }
    return { neu, gewachsen, ueberholt };
}
