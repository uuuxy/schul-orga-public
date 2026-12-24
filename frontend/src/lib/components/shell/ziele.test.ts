import { describe, expect, it } from 'vitest';
import { eigeneSeiten, istAktiv, vorgelesen, zieleLehrkraft, zieleSchulleitung } from './ziele';

const nichts = { beteiligt: false, gefragt: 0, zweigleitung: false, unterricht: false };
const namen = (ziele: { label: string }[]) => ziele.map((z) => z.label);

describe('Ziele der Navigation', () => {
    it('zeigt einer Lehrkraft nur, was sie betrifft', () => {
        expect(namen(zieleLehrkraft(nichts))).toEqual(['Neuer Antrag', 'Meine Anträge']);
        expect(namen(eigeneSeiten({ beteiligt: true, gefragt: 2, zweigleitung: true, unterricht: true }))).toEqual([
            'Meine Anträge', 'Meine Freigaben', 'Mein Zweig', 'Mein Unterricht',
        ]);
    });

    it('zeigt Planung und Einstellungen nur Administratoren', () => {
        expect(namen(zieleSchulleitung(0, true))).toEqual(['Anträge', 'Kalender', 'Planung', 'Neuer Antrag', 'Einstellungen']);
        expect(namen(zieleSchulleitung(0, false))).toEqual(['Anträge', 'Kalender', 'Neuer Antrag']);
    });

    it('nennt die Zahl nur, wenn es etwas zu zählen gibt', () => {
        expect(vorgelesen(zieleSchulleitung(3, true)[0])).toBe('Anträge, 3 zur Entscheidung');
        expect(vorgelesen(zieleSchulleitung(0, true)[0])).toBe('Anträge');
    });

    it('hebt genau ein Ziel hervor, auch auf Unterseiten', () => {
        const aktiv = (pfad: string) => namen(zieleSchulleitung(0, true).filter((z) => istAktiv(z, pfad)));
        expect(aktiv('/dashboard')).toEqual(['Anträge']);
        expect(aktiv('/dashboard/kalender/zweige')).toEqual(['Kalender']);
        expect(aktiv('/')).toEqual(['Neuer Antrag']);
        expect(aktiv('/meine-antraege')).toEqual([]);
    });
});
