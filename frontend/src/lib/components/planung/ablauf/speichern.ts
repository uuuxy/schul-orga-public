/**
 * speichern.ts – Klassen oder Kurse speichern. Fielen dabei welche weg, zu denen es schon Wünsche
 * oder Zuteilungen gibt, lehnt der Server ab und nennt sie; dann fragt speichern nach.
 */
import { ApiError, fehlertext } from "#lib/api/errors.ts";
import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
import { toastState } from "#lib/state/toastState.svelte.ts";

/** Fragt nach, bevor Ungespeichertes verloren geht. */
export async function darfSchliessen(geaendert: boolean): Promise<boolean> {
    return !geaendert || bestaetigen({ titel: "Änderungen verwerfen?", text: "Sie sind noch nicht gespeichert.", bestaetigen: "Verwerfen" });
}

/** true, wenn gespeichert ist. */
export async function speichern(was: "Klassen" | "Kurse", senden: (trotzdem: boolean) => Promise<unknown>, trotzdem = false): Promise<boolean> {
    try {
        await senden(trotzdem);
        toastState.addToast(`${was} gespeichert.`, "success");
        return true;
    } catch (e) {
        const text = fehlertext(e, `Die ${was} konnten nicht gespeichert werden.`);
        if (!ApiError.isConflict(e)) toastState.addToast(text, "error");
        else if (await bestaetigen({ titel: `${was} trotzdem löschen?`, text, bestaetigen: "Löschen" })) return speichern(was, senden, true);
        return false;
    }
}
