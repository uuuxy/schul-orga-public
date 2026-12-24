// Die Listen des Vorschlags im Cockpit. Gerechnet wird er im Server (stunden/vorschlag_test.go).
import { describe, expect, it } from 'vitest';
import { fach, klasse, zuteilung } from '../../../test/planung';
import { alsZellen, jeFach } from './vorschlag';

const klassen = [klasse(1, '5f1', 5, 'F'), klasse(2, '7g1', 7)];
const faecher = [fach('M', 'Mathematik'), fach('D', 'Deutsch'), fach('PH', 'Physik')];

describe('jeFach', () => {
    it('nennt je Fach die Klassen in der Reihenfolge der Matrix, mit den Kürzeln, wo es welche gibt', () => {
        const zellen = [
            { class_id: 2, subject_id: 'M', kuerzel: ['WEB'] },
            { class_id: 1, subject_id: 'M', kuerzel: ['KLE', 'MUE'] },
            { class_id: 2, subject_id: 'D', kuerzel: [] },
        ];
        expect(jeFach(zellen, klassen, faecher).map((f) => `${f.fach.name}: ${f.text}`)).toEqual(['Deutsch: 7g1', 'Mathematik: 5f1: KLE, MUE · 7g1: WEB']);
    });

    it('zeigt nur, was der Filter des Cockpits zeigt', () => {
        const zellen = alsZellen([zuteilung('MUE', 1), zuteilung('WEB', 2, 'PH')]);
        expect(jeFach(zellen, [klassen[0]], faecher).map((f) => f.text)).toEqual(['5f1: MUE']);
        expect(jeFach(zellen, klassen, [faecher[1]])).toEqual([]);
    });
});
