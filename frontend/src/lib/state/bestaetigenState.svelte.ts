/**
 * bestaetigenState.svelte.ts – Ja/Nein-Fragen im M3-Dialog statt window.confirm().
 *
 * bestaetigen() antwortet wie confirm(), nur als Promise:
 *
 *   if (!(await bestaetigen({ titel: "Kategorie löschen?", bestaetigen: "Löschen" }))) return;
 *
 * Gezeigt wird die Frage von BestaetigenDialog.svelte, das einmal im Layout steht. Wie bei
 * Material 3 und in den Google-Apps: Der Titel ist die Frage, der Knopf nennt das Verb, und
 * es gibt keinen roten Knopf; was die Aktion bedeutet, sagen Titel, Text und Verb.
 */
export interface Frage {
    /** Die Frage selbst, z. B. „Phase vorzeitig beenden?“ – nicht „Sind Sie sicher?“ */
    titel: string;
    /** Was danach passiert, wenn der Titel das nicht allein sagt. */
    text?: string;
    /** Das Verb auf dem Knopf: „Löschen“, „Beenden“, „Zurückziehen“ */
    bestaetigen: string;
}

export type OffeneFrage = Frage & { antworten: (ja: boolean) => void };

// .raw: Die Frage wird nur ersetzt, nie verändert, und der Vergleich unten braucht das
// Objekt selbst, keinen Proxy.
let offen: OffeneFrage | null = $state.raw(null);

export function bestaetigen(frage: Frage): Promise<boolean> {
    offen?.antworten(false); // Eine noch offene Frage gilt als abgebrochen.
    return new Promise((resolve) => {
        const diese: OffeneFrage = {
            ...frage,
            antworten(ja: boolean) {
                if (offen === diese) offen = null;
                resolve(ja);
            },
        };
        offen = diese;
    });
}

export const bestaetigenState = {
    get offen() {
        return offen;
    },
};
