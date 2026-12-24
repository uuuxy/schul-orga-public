import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ApiError } from '#lib/api/errors.ts';
import type { Wish } from '#lib/models/api.gen.ts';
import { wunsch } from '../../test/planung';
import { eingefuegt, eintraege } from './eintraege';
import { toastState } from './toastState.svelte';

/** Eine Antwort des Servers, die erst kommt, wenn der Test sie schickt. */
function spaeter<T>() {
    let schicke!: (wert: T) => void;
    let scheitere!: (grund: unknown) => void;
    const antwort = new Promise<T>((ja, nein) => ([schicke, scheitere] = [ja, nein]));
    return { antwort, schicke, scheitere };
}

const abgelehnt = (status = 409) => new ApiError(status, 'CONFLICT', 'Die Abfrage ist beendet.');
const mich = () => ({ ...wunsch('MUE', 1), id: undefined });

describe('eintraege', () => {
    let liste: Wish[];
    let e: ReturnType<typeof eintraege<Wish>>;
    const stand = () => liste.map((w) => `${w.user_kuerzel}${w.priority}`);

    beforeEach(() => {
        liste = [];
        e = eintraege<Wish>(() => liste, (schritt) => (liste = schritt(liste)));
        vi.spyOn(toastState, 'addToast').mockReset();
    });

    it('zeigt einen Eintrag sofort und behält danach den des Servers', async () => {
        const { antwort, schicke } = spaeter<Wish>();
        const fertig = e.hinzufuegen(mich(), () => antwort, '');
        expect(stand()).toEqual(['MUE1']);
        expect(liste[0].id).toBeLessThan(0);
        const gespeichert = wunsch('MUE', 1);
        liste = eingefuegt(liste, gespeichert); // die Live-Meldung kommt vor der Antwort
        schicke(gespeichert);
        expect(await fertig).toBe(true);
        expect(liste).toEqual([gespeichert]);
    });

    it('stellt den alten Stand wieder her, wenn der Server ablehnt, und sagt warum', async () => {
        const vorher = wunsch('MUE', 3);
        liste = [wunsch('WEB', 1), vorher];
        const { antwort, scheitere } = spaeter<Wish>();
        const fertig = e.hinzufuegen(mich(), () => antwort, 'Nicht gespeichert.');
        expect(stand()).toEqual(['WEB1', 'MUE1']); // die neue Stufe ersetzt die alte
        scheitere(abgelehnt());
        expect(await fertig).toBe(false);
        expect(stand()).toEqual(['WEB1', 'MUE3']);
        expect(toastState.addToast).toHaveBeenCalledWith('Die Abfrage ist beendet.', 'error');
    });

    it('löscht einen Eintrag, der noch unterwegs ist, unter der Nummer des Servers', async () => {
        const { antwort, schicke } = spaeter<Wish>();
        const fertig = e.hinzufuegen(mich(), () => antwort, '');
        const loeschen = vi.fn().mockResolvedValue(undefined);
        const weg = e.entfernen(liste[0].id, loeschen, '');
        const gespeichert = wunsch('MUE', 1);
        schicke(gespeichert);
        await Promise.all([fertig, weg]);
        expect(loeschen).toHaveBeenCalledWith(gespeichert.id);
        expect(liste).toEqual([]);
    });

    it('holt einen Eintrag zurück, wenn das Löschen scheitert, außer es gab ihn schon nicht mehr', async () => {
        const [a, b] = [wunsch('MUE', 1), wunsch('WEB', 2)];
        liste = [a, b];
        await e.entfernen(a.id, () => Promise.reject(new Error('Netz')), 'Nicht gelöscht.');
        expect(stand().sort()).toEqual(['MUE1', 'WEB2']);
        expect(toastState.addToast).toHaveBeenLastCalledWith('Nicht gelöscht.', 'error');
        await e.entfernen(b.id, () => Promise.reject(abgelehnt(404)), 'Nicht gelöscht.');
        expect(stand()).toEqual(['MUE1']);
        expect(toastState.addToast).toHaveBeenCalledTimes(1);
    });
});
