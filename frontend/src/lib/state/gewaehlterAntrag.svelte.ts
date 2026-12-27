/**
 * gewaehlterAntrag.svelte.ts – der Antrag, der neben der Liste offen ist (?antrag=42), in beiden
 * Reitern der Seite „Anträge“. Er kommt aus der Liste. Steht er dort nicht (mehr), etwa weil gerade
 * jemand anderes entschieden hat, kommt er einzeln vom Server: So verschwindet er niemandem unter den
 * Händen, auch nicht mitten in der Begründung.
 */
import { untrack } from 'svelte';
import { ApiError } from '#lib/api/errors.ts';
import { taskService } from '#lib/api/taskService.ts';
import type { Task } from '#lib/models/task.ts';

interface Auswahl {
    /** Die Nummer aus der Adresse, null: keiner gewählt. */
    id: number | null;
    liste: Task[];
    /** Ob die Liste schon da ist. */
    geladen: boolean;
}

export function gewaehlterAntrag(auswahl: () => Auswahl) {
    let antrag = $state.raw<Task | null>(null);
    let fehlt = $state(false);

    $effect(() => {
        const { id, liste, geladen } = auswahl();
        const inListe = liste.find((a) => a.id === id);
        fehlt = false;
        if (id === null || inListe) {
            antrag = inListe ?? null;
            return;
        }
        if (untrack(() => antrag?.id) !== id) antrag = null;
        if (!geladen) return;
        const abbruch = new AbortController();
        taskService
            .get(id, abbruch.signal)
            .then((a) => (antrag = a))
            .catch((e) => {
                if (abbruch.signal.aborted || !ApiError.isApiError(e) || e.status !== 404) return;
                antrag = null;
                fehlt = true;
            });
        return () => abbruch.abort();
    });

    return {
        get antrag() { return antrag; },
        /** Es gibt ihn nicht (mehr). */
        get fehlt() { return fehlt; },
    };
}
