import { fireEvent, render, screen } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { anmerkungen } from '#lib/api/anmerkungen.ts';
import { ApiError } from '#lib/api/errors.ts';
import { taskService } from '#lib/api/taskService.ts';
import { zusammen } from '#lib/logic/notizen.svelte.ts';
import type { Task } from '#lib/models/task.ts';
import InterneNotizen from './InterneNotizen.svelte';

const speichern = vi.spyOn(anmerkungen, 'notizenSpeichern');
const laden = vi.spyOn(taskService, 'get');
const feld = () => screen.getByRole<HTMLTextAreaElement>('textbox', { name: /Interne Notizen/ });

describe('InterneNotizen', () => {
    beforeEach(() => {
        laden.mockReset();
        speichern.mockReset().mockResolvedValue();
    });

    it('speichert beim Verlassen des Feldes, ohne Änderung aber nicht', async () => {
        render(InterneNotizen, { taskId: 7, notizen: 'alt' });
        await fireEvent.blur(feld());
        expect(speichern).not.toHaveBeenCalled();
        await fireEvent.input(feld(), { target: { value: 'neu' } });
        await fireEvent.blur(feld());
        await vi.waitFor(() => expect(speichern).toHaveBeenCalledExactlyOnceWith(7, 'alt', 'neu'));
    });

    // Vorher verwarf der Wechsel zu einem anderen Antrag, was in der letzten Sekunde getippt wurde.
    it('verliert beim Wechsel zu einem anderen Antrag nichts', async () => {
        const { unmount } = render(InterneNotizen, { taskId: 7, notizen: '' });
        await fireEvent.input(feld(), { target: { value: 'Bus noch bestellen' } });
        unmount();
        await vi.waitFor(() => expect(speichern).toHaveBeenCalledExactlyOnceWith(7, '', 'Bus noch bestellen'));
    });

    it('zeigt, was jemand anderes notiert, aber nicht über den eigenen Text', async () => {
        const { rerender } = render(InterneNotizen, { taskId: 7, notizen: 'alt' });
        await rerender({ notizen: 'von nebenan' });
        expect(feld().value).toBe('von nebenan');
        await fireEvent.input(feld(), { target: { value: 'mein Text' } });
        await rerender({ notizen: 'noch einmal von nebenan' });
        expect(feld().value).toBe('mein Text');
    });

    // Vorher blieb nur einer der beiden Texte übrig.
    it('behält beide Texte, wenn zwei zugleich schreiben', async () => {
        speichern.mockRejectedValueOnce(new ApiError(409, 'CONFLICT', 'Jemand anderes hat inzwischen etwas notiert.'));
        laden.mockResolvedValue({ internal_notes: 'alt\nvon nebenan' } as Task);
        render(InterneNotizen, { taskId: 7, notizen: 'alt' });
        await fireEvent.input(feld(), { target: { value: 'alt\nBus bestellen' } });
        await fireEvent.blur(feld());
        await vi.waitFor(() => expect(speichern).toHaveBeenLastCalledWith(7, 'alt\nvon nebenan', 'alt\nvon nebenan\nBus bestellen'));
        expect(feld().value).toBe('alt\nvon nebenan\nBus bestellen');
        expect(await screen.findByText('Gespeichert')).toBeInTheDocument();
    });

    it('wartet mit dem nächsten Speichern, bis das vorige durch ist', async () => {
        let fertig = () => {};
        speichern.mockImplementationOnce(() => new Promise((ok) => (fertig = ok)));
        render(InterneNotizen, { taskId: 7, notizen: '' });
        await fireEvent.input(feld(), { target: { value: 'Bus' } });
        await fireEvent.blur(feld());
        await fireEvent.input(feld(), { target: { value: 'Bus bestellen' } });
        await fireEvent.blur(feld());
        expect(speichern).toHaveBeenCalledExactlyOnceWith(7, '', 'Bus');
        fertig();
        await vi.waitFor(() => expect(speichern).toHaveBeenLastCalledWith(7, 'Bus', 'Bus bestellen'));
    });

    it('sagt, wenn es nicht geklappt hat', async () => {
        speichern.mockRejectedValueOnce(new Error('offline'));
        render(InterneNotizen, { taskId: 7, notizen: '' });
        await fireEvent.input(feld(), { target: { value: 'x' } });
        await fireEvent.blur(feld());
        expect(await screen.findByText(/^Nicht gespeichert\./)).toBeInTheDocument();
    });
});

describe('Zwei Notizen zusammen', () => {
    it.each([
        ['beide schreiben die erste Zeile', '', 'Bus', 'von nebenan', 'von nebenan\nBus'],
        ['beide hängen etwas an', 'alt', 'alt\nBus', 'alt\nvon nebenan', 'alt\nvon nebenan\nBus'],
        ['die eigene Zeile geht weiter', 'alt\nBus', 'alt\nBus bestellen', 'alt\nBus\nvon nebenan', 'alt\nvon nebenan\nBus bestellen'],
        ['die neue Zeile ist noch leer', 'a\n\nb', 'a\n\nb\n', 'a\n\nb\nvon nebenan', 'a\n\nb\nvon nebenan\n'],
        ['eine Zeile ist hier gelöscht', 'a\nb', 'a', 'a\nb\nvon nebenan', 'a\nvon nebenan'],
        ['nebenan ist alles gelöscht', 'alt', 'alt\nBus', '', 'Bus'],
        ['nebenan steht dasselbe', 'alt', 'alt\nBus', 'alt\nBus', 'alt\nBus'],
        ['nebenan ist nichts anders', 'a\nb', 'x\nb', 'a\nb', 'x\nb'],
        ['hier ist nichts anders', 'alt', 'alt', 'neu', 'neu'],
    ])('%s', (_, vorher, eigener, neuer, erwartet) => {
        expect(zusammen(vorher, eigener, neuer)).toBe(erwartet);
    });
});
