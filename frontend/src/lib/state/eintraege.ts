/**
 * eintraege.ts – die Wünsche und die Zuteilungen der Matrix. Was jemand einträgt oder entfernt, ist
 * sofort zu sehen; lehnt der Server es ab, steht es wieder wie vorher da, und die Snackbar sagt warum.
 */
import { ApiError, fehlertext } from "#lib/api/errors.ts";
import { toastState } from "./toastState.svelte";

export interface Eintrag {
    id: number;
    class_id: number;
    subject_id: string;
    user_kuerzel: string;
}

const gleicheZelle = (a: Eintrag, b: Eintrag) =>
    a.class_id === b.class_id && a.subject_id === b.subject_id && a.user_kuerzel === b.user_kuerzel;

/**
 * Fügt einen Eintrag ein oder ersetzt ihn: denselben oder den derselben Lehrkraft in derselben Zelle.
 * Sonst stünde er doppelt da, wenn die Live-Meldung vor der Antwort des Servers ankommt.
 */
export const eingefuegt = <E extends Eintrag>(liste: E[], neu: E): E[] => [...ohne(liste, neu.id).filter((e) => !gleicheZelle(e, neu)), neu];

export const ohne = <E extends Eintrag>(liste: E[], ...ids: number[]): E[] => liste.filter((e) => !ids.includes(e.id));

/** aendern bekommt jede Änderung als Schritt: So lässt sie sich an einer neu geladenen Liste wiederholen. */
export function eintraege<E extends Eintrag>(alle: () => E[], aendern: (schritt: (liste: E[]) => E[]) => void) {
    // Bis der Server eine Nummer vergeben hat, trägt ein Eintrag eine eigene, negative.
    let naechste = -1;
    const unterwegs = new Map<number, Promise<number | null>>();

    /** true, wenn der Server den Eintrag gespeichert hat. */
    async function hinzufuegen(entwurf: Omit<E, "id">, speichern: () => Promise<E>, misslungen: string): Promise<boolean> {
        const vorlaeufig = { ...entwurf, id: naechste-- } as E;
        const ersetzt = alle().filter((e) => gleicheZelle(e, vorlaeufig));
        aendern((liste) => eingefuegt(liste, vorlaeufig));
        const antwort = speichern();
        unterwegs.set(vorlaeufig.id, antwort.then((e) => e.id, () => null));
        try {
            const gespeichert = await antwort;
            aendern((liste) => eingefuegt(ohne(liste, vorlaeufig.id), gespeichert));
            return true;
        } catch (e) {
            aendern((liste) => ersetzt.reduce(eingefuegt, ohne(liste, vorlaeufig.id)));
            toastState.addToast(fehlertext(e, misslungen), "error");
            return false;
        }
    }

    async function entfernen(id: number, loeschen: (nummer: number) => Promise<unknown>, misslungen: string): Promise<void> {
        // Wer einen Eintrag gleich wieder entfernt, meint den gespeicherten: auf seine Nummer warten.
        const nummer = id < 0 ? await unterwegs.get(id) : id;
        if (!nummer) return;
        const entfernt = alle().filter((e) => e.id === nummer || e.id === id);
        aendern((liste) => ohne(liste, id, nummer));
        try {
            await loeschen(nummer);
        } catch (e) {
            if (ApiError.isApiError(e) && e.status === 404) return; // schon entfernt, etwa in einem anderen Fenster
            aendern((liste) => entfernt.reduce(eingefuegt, liste));
            toastState.addToast(fehlertext(e, misslungen), "error");
        }
    }

    return { hinzufuegen, entfernen };
}
