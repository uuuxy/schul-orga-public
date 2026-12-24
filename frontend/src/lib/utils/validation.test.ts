import { describe, expect, it } from 'vitest';
import { validateClassInput } from './validation';

const fehlt = (stufe: string) => `Für Klasse ${stufe} bitte den Zweig angeben, zum Beispiel ${stufe}G, ${stufe}R oder ${stufe}H.`;

describe('Zweig in der Klassenangabe', () => {
    it.each([
        '', null, undefined,
        '1a', '5a', '6b', '11a', '12b', // hier gibt es keinen Zweig
        '7G', '8R', '9H', '10G', '07G', '7g', '10h', '9G2', '7 G', ' 10 R ',
        '5a, 6b', '7G, 8R', '5a, 7G', '7G & 8R', '7G + 8R', '7G/8R', '7G, ',
    ])('vollständig: %j', (eingabe) => {
        expect(validateClassInput(eingabe)).toBeNull();
    });

    it.each([
        ['7', '7'], ['10', '10'], ['7a', '7'], ['10d', '10'], ['07e', '07'], ['7X', '7'],
        ['7a, 8R', '7'], ['7G, 8b', '8'], ['5a, 7X', '7'],
    ])('ohne Zweig: %s', (eingabe, stufe) => {
        expect(validateClassInput(eingabe)).toBe(fehlt(stufe));
    });
});
