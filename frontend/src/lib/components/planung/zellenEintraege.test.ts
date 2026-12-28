import { describe, it, expect } from 'vitest';
import { zellenEintraege, zellenTon } from './zellenEintraege';
import { istPrioritaet, prioritaetWort, PRIORITAETEN } from './prioritaet';
import { wunsch, zuteilung } from '../../../test/planung';

describe('zellenEintraege', () => {
    it('lists assignments first, then the remaining wishes by level', () => {
        const eintraege = zellenEintraege(
            [wunsch('PFL', 3), wunsch('ABC', 1), wunsch('FLA', 2)],
            [zuteilung('FLA'), zuteilung('XYZ')]
        );
        expect(eintraege.map((e) => [e.kuerzel, e.prio, !!e.zuteilung])).toEqual([
            ['FLA', 2, true], // zugeteilt und gewünscht: einmal, mit der Stufe des Wunsches
            ['XYZ', null, true], // zugeteilt ohne Wunsch
            ['ABC', 1, false],
            ['PFL', 3, false]
        ]);
    });

    it('an assignment never turns into a wish', () => {
        const [eintrag] = zellenEintraege([], [zuteilung('FLA')]);
        expect(eintrag.wunsch).toBeNull();
        expect(eintrag.prio).toBeNull();
    });
});

describe('zellenTon', () => {
    const ton = (stufen: number[], konfliktImVorschlag?: boolean) =>
        zellenTon(zellenEintraege(stufen.map((stufe, i) => wunsch(`L${i}`, stufe)), []), konfliktImVorschlag);

    it('wer es sich als Einziger am stärksten wünscht, ist ein klarer Kandidat', () => {
        expect(ton([])).toBe('leer');
        expect(ton([3])).toBe('kandidat');
        expect(ton([2, 1, 2])).toBe('kandidat');
    });
    it('gleich starke Wünsche sind ein Konflikt, eine Zuteilung entscheidet ihn', () => {
        expect(ton([1, 1])).toBe('konflikt');
        expect(ton([3, 2, 2])).toBe('konflikt');
        expect(zellenTon(zellenEintraege([wunsch('FLA', 1), wunsch('PFL', 1)], [zuteilung('FLA')]))).toBe('entschieden');
    });
    it('ist der Vorschlag offen, gilt sein Urteil: Er kennt auch die Stunden', () => {
        expect(ton([1, 2, 2], true)).toBe('konflikt'); // die erste Lehrkraft hat ihre Stunden schon
        expect(ton([1, 1], false)).toBe('leer'); // beide haben sie schon
    });
});

describe('prioritaet', () => {
    it('names the three levels in words', () => {
        expect(PRIORITAETEN.map((p) => p.wort)).toEqual(['Sehr gern', 'Gern', 'Wenn nötig']);
        expect(prioritaetWort(1)).toBe('Sehr gern');
        expect(prioritaetWort(4)).toBe('');
        expect(prioritaetWort(null)).toBe('');
    });

    it('accepts only 1, 2 and 3', () => {
        expect([0, 1, 2, 3, 4, '1', null].map(istPrioritaet)).toEqual([false, true, true, true, false, false, false]);
    });
});
