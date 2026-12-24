/**
 * uiState.svelte.ts – was mehrere Seiten teilen: das Schuljahr, mit dem die Planung arbeitet.
 */

/** „26/27“ für das Schuljahr, das im Jahr beginnt. */
const schuljahrAb = (beginn: number) => [beginn, beginn + 1].map((j) => String(j % 100).padStart(2, '0')).join('/');

/** In welchem Kalenderjahr das laufende Schuljahr begonnen hat; es wechselt am 1. August. */
function beginnLaufendes(heute = new Date()): number {
    return heute.getMonth() < 7 ? heute.getFullYear() - 1 : heute.getFullYear();
}

class UIState {
    /** Das Schuljahr der Planung: auf der Planungsseite die Wahl der Schulleitung (?jahr=), im
     *  Assistenten das, für das der Server gerade plant. */
    schoolYear = $state<string>(schuljahrAb(beginnLaufendes()));

    /** Zur Wahl stehen das vorige, das laufende und das nächste Schuljahr. */
    getAvailableSchoolYears(): string[] {
        return [-1, 0, 1].map((abstand) => schuljahrAb(beginnLaufendes() + abstand));
    }
}

export const uiState = new UIState();
