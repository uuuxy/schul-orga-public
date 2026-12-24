import { fireEvent, render, screen } from '@testing-library/svelte';
import { describe, expect, it, vi } from 'vitest';
import Ladezustand from './Ladezustand.svelte';

describe('Ladezustand', () => {
    // Bekäme das Laden den Klick mit, hielte `laden(still = false)` ihn für „still“: Die Seite zeigte
    // während des neuen Versuchs „Sie haben noch keinen Antrag gestellt“ statt des Platzhalters.
    it('gibt „Erneut versuchen“ ohne den Klick weiter', async () => {
        const onerneut = vi.fn();
        render(Ladezustand, { laedt: false, fehler: 'Ihre Anträge konnten nicht geladen werden.', onerneut });
        expect(screen.getByRole('alert')).toHaveTextContent('Ihre Anträge konnten nicht geladen werden.');
        await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
        expect(onerneut.mock.calls).toEqual([[]]);
    });

    it('zeigt den Platzhalter, solange der neue Versuch läuft', async () => {
        let fertig!: () => void;
        render(Ladezustand, { laedt: false, fehler: 'Keine Verbindung.', onerneut: () => new Promise<void>((ja) => (fertig = ja)) });
        await fireEvent.click(screen.getByRole('button', { name: 'Erneut versuchen' }));
        expect(screen.queryByRole('alert')).toBeNull();
        expect(screen.getByRole('status')).toHaveTextContent('Wird geladen');
        fertig();
        expect(await screen.findByRole('alert')).toHaveTextContent('Keine Verbindung.'); // auch dieser scheiterte
    });
});
