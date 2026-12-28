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

const zelle = (classId: number, subjectId: string) => `${classId}-${subjectId}`;
const dasselbe = <T>(a: T[], b: T[] | undefined): b is T[] => a.length === b?.length && a.every((x, i) => x === b[i]);

/** Liefert die Liste vom letzten Mal, solange dasselbe darin steht: Was davon abhängt, zeichnet dann nicht neu. */
export function gleichbleibend<T>(): (liste: T[]) => T[] {
    let zuletzt: T[] = [];
    return (liste) => (zuletzt = dasselbe(liste, zuletzt) ? zuletzt : liste);
}

/**
 * Ordnet die Einträge ihren Zellen zu, damit nicht jede die ganze Liste durchsucht. Eine Zelle, in der
 * sich nichts geändert hat, behält ihre Liste: Von über tausend zeichnet nur die eine neu, um die es geht.
 */
export function jeZelle<E extends Eintrag>(): (liste: E[]) => (classId: number, subjectId: string) => E[] {
    const KEINE: E[] = [];
    let zuletzt = new Map<string, E[]>();
    return (liste) => {
        const zellen = new Map<string, E[]>();
        for (const e of liste) {
            const z = zelle(e.class_id, e.subject_id);
            zellen.set(z, [...(zellen.get(z) ?? []), e]);
        }
        for (const [z, inhalt] of zellen) {
            const vorher = zuletzt.get(z);
            if (dasselbe(inhalt, vorher)) zellen.set(z, vorher);
        }
        zuletzt = zellen;
        return (classId, subjectId) => zellen.get(zelle(classId, subjectId)) ?? KEINE;
    };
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
            aendern((liste) => ersetzt.reduce((l, alt) => eingefuegt(l, alt), ohne(liste, vorlaeufig.id)));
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
            aendern((liste) => entfernt.reduce((l, alt) => eingefuegt(l, alt), liste));
            toastState.addToast(fehlertext(e, misslungen), "error");
        }
    }

    return { hinzufuegen, entfernen };
}
