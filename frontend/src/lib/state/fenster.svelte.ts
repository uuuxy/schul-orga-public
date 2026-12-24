/**
 * fenster.svelte.ts – welche Dialoge offen sind, der oberste zuletzt. Solange einer offen ist, sperrt
 * der Browser alles dahinter, auch die Snackbar des Layouts: Dann zeigt der oberste die Meldungen.
 */
import { untrack } from 'svelte';

class Fenster {
    #offen = $state.raw<string[]>([]);
    oberstes = $derived(this.#offen.at(-1));

    /** Meldet einen Dialog an und liefert, was ihn wieder abmeldet. */
    oeffnen(id: string): () => void {
        this.#offen = [...untrack(() => this.#offen), id];
        return () => (this.#offen = this.#offen.filter((f) => f !== id));
    }
}

export const fenster = new Fenster();
