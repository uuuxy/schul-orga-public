import { describe, it, expect } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';
import { flushSync } from 'svelte';
import BestaetigenDialog from './BestaetigenDialog.svelte';
import { bestaetigen } from '#lib/state/bestaetigenState.svelte.ts';

describe('BestaetigenDialog', () => {
    it('zeigt Frage, Text und Verb; das Verb antwortet mit Ja und schließt', async () => {
        render(BestaetigenDialog);
        const antwort = bestaetigen({
            titel: 'Phase vorzeitig beenden?',
            text: 'Lehrkräfte können danach keine Wünsche mehr abgeben.',
            bestaetigen: 'Beenden',
        });
        flushSync();

        const dialog = screen.getByRole('dialog', { name: 'Phase vorzeitig beenden?' });
        expect(dialog).toHaveAttribute('open');
        expect(screen.getByText('Lehrkräfte können danach keine Wünsche mehr abgeben.')).toBeInTheDocument();

        await fireEvent.click(screen.getByRole('button', { name: 'Beenden' }));

        await expect(antwort).resolves.toBe(true);
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('nimmt Abbrechen als Nein', async () => {
        render(BestaetigenDialog);
        const antwort = bestaetigen({ titel: 'Kategorie löschen?', bestaetigen: 'Löschen' });
        flushSync();

        await fireEvent.click(screen.getByRole('button', { name: 'Abbrechen' }));

        await expect(antwort).resolves.toBe(false);
    });

    it('nimmt Escape als Nein und lässt den Browser das Fenster nicht selbst schließen', async () => {
        render(BestaetigenDialog);
        const antwort = bestaetigen({ titel: 'Kategorie löschen?', bestaetigen: 'Löschen' });
        flushSync();

        const escape = new Event('cancel', { cancelable: true });
        await fireEvent(screen.getByRole('dialog'), escape);

        expect(escape.defaultPrevented).toBe(true);
        await expect(antwort).resolves.toBe(false);
    });
});
