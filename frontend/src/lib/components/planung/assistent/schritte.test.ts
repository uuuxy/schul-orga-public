import { describe, it, expect } from 'vitest';
import { bilanzHinweis, nachbar, schrittAus, stundenJeStufe } from './schritte';
import { wunsch } from '../../../../test/planung';

describe('Schritte', () => {
    it('reads the step from the address, unknown leads to the first', () => {
        expect(schrittAus('wuensche')).toBe('wuensche');
        expect(schrittAus('quatsch')).toBe('stunden');
        expect(schrittAus(null)).toBe('stunden');
    });

    it('knows its neighbours and stops at the edges', () => {
        expect(nachbar('stunden', -1)).toBeNull();
        expect(nachbar('stunden', 1)).toBe('weiterfuehren');
        expect(nachbar('absenden', 1)).toBeNull();
    });
});

describe('stundenJeStufe', () => {
    it('sums only own wishes, by level, with the hours per cell', () => {
        const stunden = (classId: number) => (classId === 1 ? 5 : 3);
        const summe = stundenJeStufe(
            [wunsch('FLA', 1, 1), wunsch('FLA', 1, 2), wunsch('FLA', 3, 2), wunsch('PFL', 1, 1), wunsch('FLA', 0, 1)],
            'FLA',
            stunden
        );
        expect(summe).toEqual([8, 0, 3]);
    });
});

describe('bilanzHinweis', () => {
    it('asks for the Deputat first, then only speaks up when "Sehr gern" exceeds the Soll', () => {
        expect(bilanzHinweis(null, 10)).toContain('Deputat');
        expect(bilanzHinweis(23.5, 20)).toBe('');
        expect(bilanzHinweis(23.5, 26)).toBe('„Sehr gern“ ergibt 26 Std., mehr als Ihr Soll von 23,5 Std. Das ist möglich, die Schulleitung wählt dann aus.');
    });
});
