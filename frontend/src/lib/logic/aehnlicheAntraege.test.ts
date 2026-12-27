import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { taskService } from '#lib/api/taskService.ts';
import type { AntragOhneInternes } from '#lib/models/task.ts';
import { gespeichert } from '../../test/antrag';
import { AehnlicheAntraege } from './aehnlicheAntraege.svelte';
import { AntragsLogik } from './antragsLogik.svelte';

const PAUSE = 500;
const treffer = (id: number) => ({ similar_tasks: [{ id } as AntragOhneInternes] });
const formular = () => Object.assign(new AntragsLogik('Sonstiges'), { titel: 'Lesung', klasse: '7G', datum: '2027-03-01' });

describe('AehnlicheAntraege', () => {
    beforeEach(() => void vi.useFakeTimers());
    afterEach(() => {
        vi.useRealTimers();
        vi.restoreAllMocks();
    });

    it('fragt nach mehreren schnellen Änderungen einmal, mit dem letzten Stand', async () => {
        const frage = vi.spyOn(taskService, 'checkDuplicates').mockResolvedValue(treffer(1));
        const form = formular();
        const aehnliche = new AehnlicheAntraege(form);
        aehnliche.suchen();
        form.klasse = '8R';
        aehnliche.suchen();
        await vi.advanceTimersByTimeAsync(PAUSE);
        expect(frage).toHaveBeenCalledOnce();
        expect(frage).toHaveBeenCalledWith(expect.objectContaining({ class: '8R', category: 'Sonstiges' }));
        expect(aehnliche.liste.map((a) => a.id)).toEqual([1]);
    });

    it('zeigt nur die Antwort auf die letzte Frage, auch wenn eine ältere später kommt', async () => {
        vi.spyOn(taskService, 'checkDuplicates')
            .mockImplementationOnce(() => new Promise((fertig) => setTimeout(() => fertig(treffer(1)), 3000)))
            .mockResolvedValueOnce(treffer(2));
        const aehnliche = new AehnlicheAntraege(formular());
        aehnliche.suchen();
        await vi.advanceTimersByTimeAsync(PAUSE);
        aehnliche.suchen();
        await vi.advanceTimersByTimeAsync(5000);
        expect(aehnliche.liste.map((a) => a.id)).toEqual([2]);
    });

    it('fragt nicht ohne Klasse, beim Bearbeiten und nach dem Schließen', async () => {
        const frage = vi.spyOn(taskService, 'checkDuplicates').mockResolvedValue(treffer(1));
        const ohneKlasse = new AehnlicheAntraege(Object.assign(formular(), { klasse: '' }));
        const bearbeitet = new AehnlicheAntraege(new AntragsLogik('Sonstiges', gespeichert()));
        const verlassen = new AehnlicheAntraege(formular());
        for (const a of [ohneKlasse, bearbeitet, verlassen]) a.suchen();
        verlassen.beenden();
        await vi.advanceTimersByTimeAsync(PAUSE);
        expect(frage).not.toHaveBeenCalled();
        expect(ohneKlasse.liste).toEqual([]);
    });
});
