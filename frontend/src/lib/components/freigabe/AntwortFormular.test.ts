import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';
import AntwortFormular from './AntwortFormular.svelte';

// Ein Einwand braucht eine Begründung: Fehlt sie, zeigt das Feld den Fehler (M3), es geht nichts raus.
describe('AntwortFormular', () => {
    it('schickt einen Einwand erst mit Begründung ab', async () => {
        const antworten = vi.fn().mockResolvedValue(undefined);
        render(AntwortFormular, { antworten });
        await fireEvent.click(screen.getByRole('button', { name: 'Einwand' }));
        await fireEvent.click(screen.getByRole('button', { name: 'Einwand senden' }));
        expect(antworten).not.toHaveBeenCalled();
        expect(screen.getByText('Bitte begründen Sie Ihren Einwand.')).toBeInTheDocument();

        await fireEvent.input(screen.getByRole('textbox', { name: /Begründung/ }), { target: { value: ' Halle belegt ' } });
        await fireEvent.click(screen.getByRole('button', { name: 'Einwand senden' }));
        expect(antworten).toHaveBeenCalledWith(false, 'Halle belegt');
    });

    it('stimmt auch ohne Kommentar zu', async () => {
        const antworten = vi.fn().mockResolvedValue(undefined);
        render(AntwortFormular, { antworten });
        await fireEvent.click(screen.getByRole('button', { name: 'Zustimmen' }));
        await fireEvent.click(screen.getByRole('button', { name: 'Zustimmen' }));
        expect(antworten).toHaveBeenCalledWith(true, '');
    });
});
