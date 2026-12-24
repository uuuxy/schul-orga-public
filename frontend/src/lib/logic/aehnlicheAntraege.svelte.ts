/**
 * aehnlicheAntraege.svelte.ts – hat die Klasse an dem Tag schon etwas vor, oder in derselben Woche
 * etwas von derselben Art? Das Formular fragt nach jeder Änderung, mit kurzer Pause, und zeigt es als
 * Hinweis (form/AehnlicheAntraege.svelte). Abschicken geht trotzdem.
 */
import { taskService } from '#lib/api/taskService.ts';
import type { AntragOhneInternes } from '#lib/models/task.ts';
import type { AntragsLogik } from './antragsLogik.svelte';

const PAUSE_MS = 500;

export class AehnlicheAntraege {
    liste = $state.raw<AntragOhneInternes[]>([]);
    #uhr: ReturnType<typeof setTimeout> | undefined;
    /** Nur die Antwort auf die letzte Frage zählt, auch wenn eine ältere später eintrifft. */
    #frage = 0;

    constructor(private antrag: AntragsLogik) {}

    suchen = (): void => {
        this.beenden();
        // Beim Bearbeiten fände die Suche den Antrag selbst.
        if (this.antrag.antragId === null) this.#uhr = setTimeout(() => void this.#fragen(), PAUSE_MS);
    };

    beenden = (): void => {
        clearTimeout(this.#uhr);
        this.#frage++;
    };

    async #fragen(): Promise<void> {
        const nummer = this.#frage;
        const { title, class: klasse, category, due_date } = this.antrag.payload();
        // Ein Hinweis, keine Prüfung: Kommt keine Antwort, bleibt er eben weg.
        const antwort = klasse && due_date
            ? await taskService.checkDuplicates({ title, class: klasse, category, due_date }).catch(() => null)
            : null;
        if (nummer === this.#frage) this.liste = antwort?.similar_tasks ?? [];
    }
}
