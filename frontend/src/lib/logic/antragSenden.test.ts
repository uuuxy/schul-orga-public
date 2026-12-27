import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { antragAendern } from '#lib/api/antragAendern.ts';
import { ApiError } from '#lib/api/errors.ts';
import { taskService } from '#lib/api/taskService.ts';
import { toastState } from '#lib/state/toastState.svelte.ts';
import { gespeichert } from '../../test/antrag';
import { AntragSenden, PAUSE_MS } from './antragSenden.svelte';
import { AntragsLogik } from './antragsLogik.svelte';

describe('AntragSenden', () => {
    const stellen = vi.spyOn(taskService, 'create');
    const hochladen = vi.spyOn(taskService, 'uploadAttachment');
    const aendern = vi.spyOn(antragAendern, 'speichern');
    const melden = vi.spyOn(toastState, 'addToast');
    let form: AntragsLogik;
    let fertig: ReturnType<typeof vi.fn<() => void>>;
    let senden: AntragSenden;

    beforeEach(() => {
        vi.useFakeTimers();
        for (const s of [stellen, hochladen, aendern, melden]) s.mockReset();
        stellen.mockResolvedValue({ id: 7, bekannt: false });
        hochladen.mockResolvedValue({ id: 3, url: '' });
        aendern.mockResolvedValue();
        form = new AntragsLogik('Sonstiges');
        form.titel = 'Projekttag';
        fertig = vi.fn<() => void>();
        senden = new AntragSenden(form, fertig);
    });
    afterEach(() => {
        senden.beenden();
        vi.useRealTimers();
    });

    const nummern = () => stellen.mock.calls.map(([antrag]) => antrag.einreichung);

    it('wartet ohne Verbindung und schickt denselben Antrag von selbst, die Anhänge nur einmal', async () => {
        form.dateien = [new File(['x'], 'plan.pdf')];
        stellen.mockRejectedValueOnce(ApiError.networkError());
        await senden.absenden();
        expect(senden.wartet).toBe(true);
        expect(fertig).not.toHaveBeenCalled();
        expect(melden).not.toHaveBeenCalled();

        await vi.advanceTimersByTimeAsync(PAUSE_MS);
        expect(fertig).toHaveBeenCalledOnce();
        expect(senden.wartet).toBe(false);
        expect(hochladen).toHaveBeenCalledOnce();
        expect(stellen.mock.lastCall?.[0]).toMatchObject({ title: 'Projekttag', attachments: [{ id: 3 }] });
        expect(new Set(nummern()).size).toBe(1);
        expect(nummern()[0]).toBeTruthy();
    });

    it.each([ApiError.timeout(), new ApiError(502, 'SERVER_ERROR', 'Bad Gateway')])('wartet auch bei: $message', async (fehler) => {
        stellen.mockRejectedValueOnce(fehler);
        await senden.absenden();
        expect(senden.wartet).toBe(true);
    });

    it('schickt nichts von selbst ab, woran jemand gerade weiterschreibt', async () => {
        stellen.mockRejectedValueOnce(ApiError.networkError());
        await senden.absenden();
        form.titel = 'Projekttag im';
        expect(senden.wartet).toBe(false);
        await vi.advanceTimersByTimeAsync(5 * PAUSE_MS);
        expect(stellen).toHaveBeenCalledOnce();
    });

    it('trägt nach, was seit einem Versuch anders ist, der doch ankam', async () => {
        stellen.mockRejectedValueOnce(ApiError.networkError()).mockResolvedValueOnce({ id: 7, bekannt: true });
        await senden.absenden();
        form.titel = 'Projekttag Wasser';
        await senden.absenden();
        expect(aendern).toHaveBeenCalledExactlyOnceWith(7, expect.objectContaining({ title: 'Projekttag Wasser' }));
        expect(fertig).toHaveBeenCalledOnce();
    });

    it('ändert nichts, wenn der Antrag so ankam, wie er dasteht', async () => {
        stellen.mockRejectedValueOnce(ApiError.networkError()).mockResolvedValueOnce({ id: 7, bekannt: true });
        await senden.absenden();
        await vi.advanceTimersByTimeAsync(PAUSE_MS);
        expect(aendern).not.toHaveBeenCalled();
        expect(fertig).toHaveBeenCalledOnce();
    });

    it('sagt, was der Server ablehnt, und versucht es nicht von selbst noch einmal', async () => {
        stellen.mockRejectedValue(new ApiError(400, 'VALIDATION_ERROR', 'Das Datum fehlt.'));
        await senden.absenden();
        await vi.advanceTimersByTimeAsync(5 * PAUSE_MS);
        expect(stellen).toHaveBeenCalledOnce();
        expect(melden).toHaveBeenCalledExactlyOnceWith('Das Datum fehlt.', 'error');
        expect(senden.laeuft).toBe(false);
    });

    describe('beim Bearbeiten', () => {
        const laden = vi.spyOn(antragAendern, 'laden');
        const anders = new ApiError(409, 'CONFLICT', 'Jemand anderes hat den Antrag inzwischen geändert.');

        beforeEach(() => {
            laden.mockReset();
            form = new AntragsLogik('Sonstiges', gespeichert());
            form.titel = 'Mein Titel';
            senden = new AntragSenden(form, fertig);
        });

        it('überschreibt nicht, was jemand anderes gespeichert hat: Erst steht es im Formular, dann geht beides ab', async () => {
            aendern.mockRejectedValueOnce(anders);
            laden.mockResolvedValue(gespeichert({ due_date: '2027-03-08T00:00:00Z', fassung: 1 }));
            await senden.absenden();
            expect(aendern).toHaveBeenLastCalledWith(7, expect.objectContaining({ fassung: 0 }));
            expect([senden.inzwischen, form.datum]).toEqual([['Termin'], '2027-03-08']);
            expect(fertig).not.toHaveBeenCalled();
            expect(melden).not.toHaveBeenCalled();

            await senden.absenden();
            expect(aendern).toHaveBeenLastCalledWith(7, expect.objectContaining({ title: 'Mein Titel', due_date: '2027-03-08T00:00:00Z', fassung: 1 }));
            expect(fertig).toHaveBeenCalledOnce();
        });

        it.each([
            ['es an etwas anderem liegt', () => laden.mockResolvedValue(gespeichert())],
            ['er sich nicht mehr bearbeiten lässt', () => laden.mockRejectedValue(anders)],
        ])('sagt, was der Server sagt, wenn %s', async (_, vorbereiten) => {
            vorbereiten();
            aendern.mockRejectedValue(anders);
            await senden.absenden();
            expect(senden.inzwischen).toBeNull();
            expect(melden).toHaveBeenCalledExactlyOnceWith(anders.message, 'error');
        });
    });

    it('lädt die Dateien neu hoch, wenn der Server einen Anhang nicht mehr hat', async () => {
        form.dateien = [new File(['x'], 'plan.pdf')];
        stellen.mockRejectedValueOnce(new ApiError(409, 'CONFLICT', 'Ein Anhang ist nicht mehr da.'));
        await senden.absenden();
        await senden.absenden();
        expect(hochladen).toHaveBeenCalledTimes(2);
        expect(fertig).toHaveBeenCalledOnce();
    });
});
