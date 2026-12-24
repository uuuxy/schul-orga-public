import { fireEvent, render, screen } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { anmerkungen } from '#lib/api/anmerkungen.ts';
import InterneNotizen from './InterneNotizen.svelte';

vi.mock('#lib/api/anmerkungen.ts', () => ({ anmerkungen: { notizenSpeichern: vi.fn(() => Promise.resolve()) } }));
const speichern = vi.mocked(anmerkungen.notizenSpeichern);
const feld = () => screen.getByRole<HTMLTextAreaElement>('textbox', { name: /Interne Notizen/ });

describe('InterneNotizen', () => {
    beforeEach(() => speichern.mockClear());

    it('speichert beim Verlassen des Feldes, ohne Änderung aber nicht', async () => {
        render(InterneNotizen, { taskId: 7, notizen: 'alt' });
        await fireEvent.blur(feld());
        expect(speichern).not.toHaveBeenCalled();
        await fireEvent.input(feld(), { target: { value: 'neu' } });
        await fireEvent.blur(feld());
        expect(speichern).toHaveBeenCalledExactlyOnceWith(7, 'neu');
    });

    // Vorher verwarf der Wechsel zu einem anderen Antrag, was in der letzten Sekunde getippt wurde.
    it('verliert beim Wechsel zu einem anderen Antrag nichts', async () => {
        const { unmount } = render(InterneNotizen, { taskId: 7, notizen: '' });
        await fireEvent.input(feld(), { target: { value: 'Bus noch bestellen' } });
        unmount();
        expect(speichern).toHaveBeenCalledExactlyOnceWith(7, 'Bus noch bestellen');
    });

    it('zeigt, was jemand anderes notiert, aber nicht über den eigenen Text', async () => {
        const { rerender } = render(InterneNotizen, { taskId: 7, notizen: 'alt' });
        await rerender({ notizen: 'von nebenan' });
        expect(feld().value).toBe('von nebenan');
        await fireEvent.input(feld(), { target: { value: 'mein Text' } });
        await rerender({ notizen: 'noch einmal von nebenan' });
        expect(feld().value).toBe('mein Text');
    });

    it('sagt, wenn es nicht geklappt hat', async () => {
        speichern.mockRejectedValueOnce(new Error('offline'));
        render(InterneNotizen, { taskId: 7, notizen: '' });
        await fireEvent.input(feld(), { target: { value: 'x' } });
        await fireEvent.blur(feld());
        expect(await screen.findByText(/^Nicht gespeichert\./)).toBeInTheDocument();
    });
});
