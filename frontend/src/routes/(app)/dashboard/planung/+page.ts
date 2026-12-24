/**
 * /dashboard/planung – Was zu sehen ist, steht in der Adresse: ?ansicht=cockpit oder klassen, sonst
 * der Jahresablauf, dazu ?jahr=27/28. Ohne Jahr gilt das, für das gerade geplant wird.
 */
import { planung } from "#lib/api/planung.ts";
import { uiState } from "#lib/state/uiState.svelte.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ url }) => {
    const jahr = url.searchParams.get("jahr");
    const ansicht = url.searchParams.get("ansicht");
    if (jahr && /^\d\d\/\d\d$/.test(jahr)) {
        uiState.schoolYear = jahr;
    } else {
        // Ohne Antwort bleibt es beim laufenden Schuljahr.
        await planung.phasenstand().then((p) => (uiState.schoolYear = p.school_year)).catch(() => undefined);
    }
    return { ansicht };
};
