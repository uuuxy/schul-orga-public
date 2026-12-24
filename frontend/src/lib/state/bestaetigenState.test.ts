import { describe, it, expect } from 'vitest';
import { bestaetigen, bestaetigenState } from './bestaetigenState.svelte';

describe('bestaetigen()', () => {
    it('zeigt die Frage und antwortet mit Ja', async () => {
        const antwort = bestaetigen({ titel: 'Kategorie löschen?', bestaetigen: 'Löschen' });
        expect(bestaetigenState.offen?.titel).toBe('Kategorie löschen?');

        bestaetigenState.offen?.antworten(true);

        await expect(antwort).resolves.toBe(true);
        expect(bestaetigenState.offen).toBeNull();
    });

    it('antwortet mit Nein, wenn abgebrochen wird', async () => {
        const antwort = bestaetigen({ titel: 'Phase vorzeitig beenden?', bestaetigen: 'Beenden' });

        bestaetigenState.offen?.antworten(false);

        await expect(antwort).resolves.toBe(false);
        expect(bestaetigenState.offen).toBeNull();
    });

    it('bricht eine offene Frage ab, wenn eine neue kommt', async () => {
        const erste = bestaetigen({ titel: 'Erste?', bestaetigen: 'Ja' });
        const zweite = bestaetigen({ titel: 'Zweite?', bestaetigen: 'Ja' });

        await expect(erste).resolves.toBe(false);
        expect(bestaetigenState.offen?.titel).toBe('Zweite?');

        bestaetigenState.offen?.antworten(true);
        await expect(zweite).resolves.toBe(true);
    });

    it('lässt eine späte Antwort auf eine ersetzte Frage die neue nicht schließen', async () => {
        void bestaetigen({ titel: 'Alt?', bestaetigen: 'Ja' });
        const alt = bestaetigenState.offen;
        const neu = bestaetigen({ titel: 'Neu?', bestaetigen: 'Ja' });

        alt?.antworten(true);

        expect(bestaetigenState.offen?.titel).toBe('Neu?');
        bestaetigenState.offen?.antworten(false);
        await expect(neu).resolves.toBe(false);
    });
});
