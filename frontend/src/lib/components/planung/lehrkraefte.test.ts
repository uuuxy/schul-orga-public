import { describe, expect, it } from 'vitest';
import { auslastungKlasse, lehrkraefteFuer } from './lehrkraefte';
import { lehrkraft, wunsch } from '../../../test/planung';

const alle = ['WEB', 'ADL', 'MUE', 'KLE'].map((k) => ({ ...lehrkraft(k, { nachname: k === 'ADL' ? 'Adler' : '' }), soll: null, zugeteilt: 0 }));

describe('lehrkraefteFuer', () => {
    it('stellt voran, wer sich die Zelle wünscht, nach der Stufe', () => {
        const wuensche = [wunsch('WEB', 1), wunsch('MUE', 2), wunsch('KLE', 1, 2)];
        const kuerzel = (zelle: { classId: number; subjectId: string } | null, suche = '') => lehrkraefteFuer(alle, wuensche, zelle, suche).map((l) => `${l.kuerzel}${l.stufe ?? ''}`);
        expect(kuerzel({ classId: 1, subjectId: 'M' })).toEqual(['WEB1', 'MUE2', 'ADL', 'KLE']);
        expect(kuerzel(null)).toEqual(['ADL', 'KLE', 'MUE', 'WEB']);
        expect(kuerzel(null, ' ue ')).toEqual(['MUE']);
        // Auch der Name zählt, der Teil der Adresse nach dem @ nicht: Er ist bei allen derselbe.
        expect(kuerzel(null, 'adler')).toEqual(['ADL']);
        expect(kuerzel(null, 'schule')).toEqual([]);
    });
});

describe('auslastungKlasse', () => {
    it('warnt über dem Soll und bestätigt das erreichte, ohne Soll bleibt sie neutral', () => {
        expect(auslastungKlasse(26, 25)).toContain('error');
        expect(auslastungKlasse(25, 25)).toContain('success');
        expect(auslastungKlasse(5, 25)).toContain('surface');
        expect(auslastungKlasse(5, null)).toContain('surface');
    });
});
