// Der Klassenfilter der Matrix: Das Cockpit startet im ersten Jahrgang, der Jahrgangsfilter bietet
// nur Jahrgänge des gewählten Zweigs an (docs/ERLEDIGT.md, Schritt 5).
import { describe, expect, it, vi } from 'vitest';

const matrix = vi.hoisted(() => ({ classes: [] as { id: number; name: string; grade_level: number; school_type: string }[] }));
vi.mock('#lib/state/matrixState.svelte.ts', () => ({ matrixState: matrix }));

import { ALLE, Klassenfilter, gezeigterJahrgang, jahrgaengeIn } from './klassenfilter.svelte';
import { jahrgangName } from './zweige';

matrix.classes = ['5f1', '5f2', '7g1', '7r1', '8r1'].map((name, i) => ({
    id: i + 1,
    name,
    grade_level: parseInt(name),
    school_type: name.charAt(1).toUpperCase(),
}));
const namen = (filter: Klassenfilter) => filter.klassen.map((k) => k.name);

describe('jahrgaengeIn', () => {
    it('nennt jeden Jahrgang einmal, der Größe nach', () => {
        expect(jahrgaengeIn([10, 5, 7, 5].map((grade_level) => ({ grade_level })))).toEqual(['5', '7', '10']);
    });
});

describe('gezeigterJahrgang', () => {
    it('nimmt den gewählten, solange es ihn gibt, sonst den ersten', () => {
        expect(gezeigterJahrgang(null, ['5', '7'])).toBe('5');
        expect(gezeigterJahrgang('7', ['5', '7'])).toBe('7');
        expect(gezeigterJahrgang('6', ['5', '7'])).toBe('5');
        expect(gezeigterJahrgang(ALLE, ['5', '7'])).toBe(ALLE);
        expect(gezeigterJahrgang(null, [])).toBe(ALLE);
    });
});

describe('Klassenfilter', () => {
    it('startet im ersten Jahrgang, der Assistent bei allen', () => {
        expect(namen(new Klassenfilter())).toEqual(['5f1', '5f2']);
        expect(namen(new Klassenfilter(ALLE))).toHaveLength(5);
    });

    it('bietet nur Jahrgänge des Zweigs an und kehrt danach zum gewählten zurück', () => {
        const filter = new Klassenfilter();
        filter.jahrgang = '8';
        filter.zweig = 'Gymnasialzweig';
        expect(filter.jahrgaenge).toEqual(['7']);
        expect(filter.jahrgang).toBe('7');
        expect(namen(filter)).toEqual(['7g1']);

        filter.zweig = ALLE;
        expect(filter.jahrgang).toBe('8');
        expect(namen(filter)).toEqual(['8r1']);
    });

    it('kennt die Oberstufe als eigenen Zweig', () => {
        const klassen = matrix.classes;
        matrix.classes = [...klassen, { id: 6, name: 'ET1', grade_level: 11, school_type: 'Oberstufe' }, { id: 7, name: '12GK1', grade_level: 12, school_type: 'Oberstufe' }];
        const filter = new Klassenfilter(ALLE);
        filter.zweig = 'Oberstufe';
        expect(namen(filter)).toEqual(['ET1', '12GK1']);
        expect(filter.jahrgaenge.map((j) => jahrgangName(Number(j)))).toEqual(['Jahrgang 11 (E-Phase)', 'Jahrgang 12 (Q1/Q2)']);
        filter.zweig = 'Gymnasialzweig';
        expect(namen(filter)).toEqual(['7g1']);
        matrix.classes = klassen;
    });
});
