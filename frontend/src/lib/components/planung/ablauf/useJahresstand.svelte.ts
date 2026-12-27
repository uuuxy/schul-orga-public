/**
 * useJahresstand.svelte.ts – etwas, das zum gewählten Schuljahr gehört (der Planungsablauf, die
 * Klassen): laden, beim Wechsel des Jahres neu laden und nach jedem Schritt den neuen Stand holen.
 */
import { untrack } from "svelte";
import { ApiError, fehlertext } from "#lib/api/errors.ts";
import { toastState } from "#lib/state/toastState.svelte.ts";
import { uiState } from "#lib/state/uiState.svelte.ts";

/** Was ein Dialog braucht, um seinen Schritt auszuführen. */
export interface Steuerung {
    readonly arbeitet: boolean;
    /** true, wenn der Schritt getan ist, auch wenn jemand anderes schneller war (409): Dann steht der neue
     *  Stand da. Die Meldung steht in der Snackbar, ein Fehler auch. */
    ausfuehren: <A>(schritt: () => Promise<A>, meldung: (antwort: A) => string) => Promise<boolean>;
}

export function useJahresstand<T>(holen: (jahr: string) => Promise<T>) {
    let stand = $state.raw<T | null>(null);
    let fehler = $state("");
    let arbeitet = $state(false);

    async function laden(): Promise<void> {
        const jahr = uiState.schoolYear;
        try {
            const antwort = await holen(jahr);
            // Wer inzwischen ein anderes Schuljahr gewählt hat, soll dieses nicht mehr sehen.
            if (jahr !== uiState.schoolYear) return;
            stand = antwort;
            fehler = "";
        } catch (e) {
            if (jahr === uiState.schoolYear) fehler = fehlertext(e, "Der Stand der Planung konnte nicht geladen werden.");
        }
    }

    $effect(() => {
        void uiState.schoolYear;
        untrack(() => {
            stand = null;
            void laden();
        });
    });

    const ausfuehren: Steuerung["ausfuehren"] = async (schritt, meldung) => {
        arbeitet = true;
        try {
            toastState.addToast(meldung(await schritt()), "success");
            await laden();
            return true;
        } catch (e) {
            toastState.addToast(fehlertext(e, "Das hat nicht geklappt."), "error");
            if (!ApiError.isConflict(e)) return false;
            await laden();
            return true;
        } finally {
            arbeitet = false;
        }
    };

    return {
        get stand() { return stand; },
        get fehler() { return fehler; },
        get arbeitet() { return arbeitet; },
        laden,
        ausfuehren
    };
}
