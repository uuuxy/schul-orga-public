/**
 * klassenfilter.svelte.ts – welche Klassen die Matrix zeigt, nach Zweig und Jahrgang. Cockpit und
 * Assistent teilen sich diese Regel.
 *
 * Der Jahrgangsfilter bietet nur Jahrgänge an, die es im gewählten Zweig gibt. Fehlt der gewählte,
 * zeigt er den ersten; die Wahl bleibt aber gemerkt und gilt wieder, sobald es den Jahrgang gibt
 * (anderer Zweig, anderes Schuljahr). Ohne Wahl startet die Matrix im ersten Jahrgang, damit sie
 * nicht mit allen Klassen auf einmal aufgeht.
 */
import { matrixState } from "#lib/state/matrixState.svelte.ts";
import type { Class } from "#lib/models/api.gen.ts";
import { getBranchId } from "./zweige";

export const ALLE = "Alle";

/** Die Jahrgänge der Klassen, aufsteigend und ohne Doppelte, als Werte für ein `<select>`. */
export function jahrgaengeIn(klassen: readonly Pick<Class, "grade_level">[]): string[] {
    const sortiert = klassen.map((k) => k.grade_level).sort((a, b) => a - b);
    return sortiert.filter((jahrgang, i) => jahrgang !== sortiert[i - 1]).map(String);
}

/** Der gewählte Jahrgang, solange es ihn gibt, sonst der erste; „Alle“ bleibt „Alle“. */
export function gezeigterJahrgang(gewaehlt: string | null, jahrgaenge: readonly string[]): string {
    if (gewaehlt === ALLE) return ALLE;
    if (gewaehlt !== null && jahrgaenge.includes(gewaehlt)) return gewaehlt;
    return jahrgaenge[0] ?? ALLE;
}

export class Klassenfilter {
    /** Ein Name aus `branchDisplayNames` oder „Alle“. */
    zweig = $state(ALLE);
    #gewaehlt = $state<string | null>(null);

    /** @param jahrgang womit die Matrix startet; ohne Angabe der erste Jahrgang. */
    constructor(jahrgang: string | null = null) {
        this.#gewaehlt = jahrgang;
    }

    imZweig = $derived(matrixState.classes.filter((k) => this.zweig === ALLE || getBranchId(k.school_type) === getBranchId(this.zweig)));
    jahrgaenge = $derived(jahrgaengeIn(this.imZweig));
    klassen = $derived(this.imZweig.filter((k) => this.jahrgang === ALLE || String(k.grade_level) === this.jahrgang));

    get jahrgang(): string {
        return gezeigterJahrgang(this.#gewaehlt, this.jahrgaenge);
    }

    set jahrgang(wert: string) {
        this.#gewaehlt = wert;
    }
}
