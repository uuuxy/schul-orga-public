import { describe, expect, it } from 'vitest';
import { angabenZeilen } from './angaben';
import { lehrkraft } from '../../../test/planung';

const leer = lehrkraft('MUE');

describe('angabenZeilen', () => {
    it('zeigt nur, was angegeben ist, und ob schon abgegeben ist', () => {
        expect(angabenZeilen(undefined)).toEqual([]);
        expect(angabenZeilen(leer)).toEqual([['Abgegeben', 'noch nicht']]);
        expect(angabenZeilen({ ...leer, reduzierung: 2.5, grund: 'Personalrat', klassenleitung: 'Neu', stundenplan: ' freitags frei ', hinweis: 'bitte nicht die 7b' }).slice(0, 4)).toEqual([
            ['Reduzierung', '2,5 Std. (Personalrat)'],
            ['Klassenleitung', 'Neu übernehmen'],
            ['Stundenplan', 'freitags frei'],
            ['Hinweis', 'bitte nicht die 7b'],
        ]);
    });
});
