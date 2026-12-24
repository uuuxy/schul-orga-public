import { describe, it, expect } from 'vitest';
import { GANZE_SCHULE, klassenListe, klassenText } from './klassen';

describe('klassenListe', () => {
    it('trennt am Komma und lässt Leeres weg', () => {
        expect(klassenListe(' 7G, 8R ,,5a ')).toEqual(['7G', '8R', '5a']);
        expect(klassenListe('')).toEqual([]);
    });
});

describe('klassenText', () => {
    it('trennt die Klassen und nennt die ganze Schule beim Namen', () => {
        expect(klassenText('7a,7b')).toBe('7a, 7b');
        expect(klassenText(GANZE_SCHULE)).toBe('ganze Schule');
        expect(klassenText(undefined)).toBe('');
    });
});
