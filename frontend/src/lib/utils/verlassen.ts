/**
 * verlassen.ts – fragt nach, bevor Eingetragenes verloren geht, wie Google Kalender, wenn man einen
 * Termin schließt, ohne ihn zu speichern. Beim Schließen des Fensters fragt der Browser selbst.
 */
import { beforeNavigate, goto } from '$app/navigation';
import { bestaetigen } from '#lib/state/bestaetigenState.svelte.ts';

/** Beim Aufbau einer Seite aufrufen. ungespeichert: ob gerade etwas verloren ginge. */
export function vorDemVerlassenFragen(ungespeichert: () => boolean, frage: { titel: string; text: string }): void {
    let verworfen = false;
    beforeNavigate((wechsel) => {
        // Zur Anmeldung geht es nur, wenn die Sitzung abgelaufen ist; bleiben hilft dann nicht.
        if (verworfen || !ungespeichert() || wechsel.to?.url.pathname === '/login') return;
        wechsel.cancel();
        if (wechsel.type === 'leave') return;
        void bestaetigen({ ...frage, bestaetigen: 'Verwerfen' }).then((ja) => {
            if (!ja) return;
            verworfen = true;
            if (wechsel.type === 'popstate') history.go(wechsel.delta);
            else if (wechsel.to) void goto(wechsel.to.url);
        });
    });
}
