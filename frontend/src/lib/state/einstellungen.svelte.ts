/**
 * einstellungen.svelte.ts – die Daten der Einstellungen, eine Quelle für alle Bereiche. Nach jeder
 * Änderung lädt alles neu, auch die Antragsarten, die jede Seite im Speicher hält.
 */
import { einstellungenApi } from '#lib/api/einstellungen.ts';
import { fehlertext } from '#lib/api/errors.ts';
import { taskService } from '#lib/api/taskService.ts';
import type { Category, Department, Lehrkraft } from '#lib/models/api.gen.ts';
import { kategorien } from './kategorien.svelte';
import { toastState } from './toastState.svelte';

export class Einstellungen {
    /** Je Adresse die Rolle. */
    rollen = $state.raw<Record<string, string>>({});
    kategorien = $state.raw<Category[]>([]);
    abteilungen = $state.raw<Department[]>([]);
    lehrkraefte = $state.raw<Lehrkraft[]>([]);
    geladen = $state(false);
    fehler = $state<string | null>(null);

    laden = async (): Promise<void> => {
        this.fehler = null;
        try {
            [this.rollen, this.kategorien, this.abteilungen, this.lehrkraefte] = await Promise.all([
                einstellungenApi.rollen(),
                taskService.listCategories(),
                einstellungenApi.abteilungen(),
                einstellungenApi.lehrkraefte(),
            ]);
            this.geladen = true;
        } catch (e) {
            this.fehler = fehlertext(e, 'Die Einstellungen konnten nicht geladen werden.');
        }
    };

    /** true, wenn der Server die Änderung angenommen hat. Sonst sagt die Snackbar, was er dagegen hat. */
    aendern = async (schritt: () => Promise<unknown>, meldung: string): Promise<boolean> => {
        try {
            await schritt();
        } catch (e) {
            toastState.addToast(fehlertext(e, 'Das ließ sich nicht speichern.'), 'error');
            return false;
        }
        toastState.addToast(meldung, 'success');
        await Promise.all([this.laden(), kategorien.neuLaden()]);
        return true;
    };
}
