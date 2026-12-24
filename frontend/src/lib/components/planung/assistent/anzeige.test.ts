import { describe, it, expect } from 'vitest';
import { deputatFehler, klassenleitungText, reduzierungFehler, stundenAusText, stundenFuerFeld } from './anzeige';

describe('Stunden im Textfeld', () => {
    it('understands comma and dot, empty is null, anything else NaN', () => {
        expect(stundenAusText('25,5')).toBe(25.5);
        expect(stundenAusText(' 25.5 ')).toBe(25.5);
        expect(stundenAusText('')).toBeNull();
        expect(stundenAusText('-2')).toBeNaN();
        expect(stundenAusText('zwei')).toBeNaN();
    });

    it('writes German numbers back into the field', () => {
        expect(stundenFuerFeld(25.5)).toBe('25,5');
        expect(stundenFuerFeld(null)).toBe('');
    });

    it('names input errors at the field', () => {
        expect(deputatFehler(Number.NaN)).toContain('Zahl');
        expect(deputatFehler(41)).toBe('Höchstens 40 Stunden.');
        expect(deputatFehler(25.5)).toBe('');
        expect(reduzierungFehler(3, 2)).toBe('Höchstens so viel wie Ihr Deputat.');
        expect(reduzierungFehler(2, null)).toBe('');
    });

    it('shows the Klassenleitung in words', () => {
        expect(klassenleitungText('Fortsetzung')).toBe('Weiterführen');
        expect(klassenleitungText('')).toBe('–');
    });
});
