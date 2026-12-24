import { describe, expect, it } from 'vitest';
import { fristFehler, fruehesterBesuch } from './ubValidation';

describe('fruehesterBesuch', () => {
    it.each([
        ['Montag', '2026-11-02T12:00:00', '2026-11-05'],
        ['Mittwoch, übers Wochenende', '2026-11-04T23:59:00', '2026-11-09'],
        ['Samstag', '2026-11-07T08:00:00', '2026-11-11'],
    ])('am %s', (_, heute, frueh) => {
        expect(fruehesterBesuch(new Date(heute))).toBe(frueh);
    });
});

describe('fristFehler', () => {
    const montag = new Date('2026-11-02T12:00:00');

    it('nennt den ersten möglichen Tag', () => {
        expect(fristFehler('2026-11-04', montag)).toBe('Frühestens am Do, 05.11.2026: drei Unterrichtstage Vorlauf.');
    });
    it('schweigt, wenn es passt oder noch nichts dasteht', () => {
        expect(fristFehler('2026-11-05', montag)).toBe('');
        expect(fristFehler('', montag)).toBe('');
    });
});
