import { describe, expect, it } from 'vitest';
import { abfrageAus, ALLE, ARCHIV, OHNE_FILTER, schraenktEin, statusOptionen, zeitraumOptionen } from './filter';
import { TaskStatus } from '#lib/types/domain.ts';

const donnerstag = new Date(2026, 11, 24);
const abfrage = (patch: object) => abfrageAus({ ...OHNE_FILTER, ...patch }, donnerstag);

describe('abfrageAus', () => {
    it('lädt ohne Filter alle laufenden Anträge, den frühesten Termin zuerst', () => {
        expect(abfrage({})).toMatchObject({ archiv: false, status: undefined, date_from: '', date_to: '', sort_by: 'due_date', sort_order: 'asc' });
    });

    it('das Archiv ist kein Status, sondern dieselbe Liste mit archiv=true', () => {
        expect(abfrage({ status: ARCHIV })).toMatchObject({ archiv: true, status: undefined });
        expect(abfrage({ status: TaskStatus.Approved })).toMatchObject({ archiv: false, status: 'Approved' });
    });

    it('rechnet Wochen von Montag bis Sonntag, auch über den Jahreswechsel', () => {
        expect(abfrage({ zeitraum: 'heute' })).toMatchObject({ date_from: '2026-12-24', date_to: '2026-12-24' });
        expect(abfrage({ zeitraum: 'woche' })).toMatchObject({ date_from: '2026-12-21', date_to: '2026-12-27' });
        expect(abfrage({ zeitraum: 'naechste' })).toMatchObject({ date_from: '2026-12-28', date_to: '2027-01-03' });
        const sonntag = abfrageAus({ ...OHNE_FILTER, zeitraum: 'woche' }, new Date(2026, 11, 27));
        expect(sonntag).toMatchObject({ date_from: '2026-12-21', date_to: '2026-12-27' });
    });

    it('übernimmt den eigenen Zeitraum, auch nur mit einem Ende', () => {
        expect(abfrage({ zeitraum: 'eigener', von: '2027-01-15', bis: '' })).toMatchObject({ date_from: '2027-01-15', date_to: '' });
    });

    it('sortiert nach Termin oder Eingang, auf und ab', () => {
        expect(abfrage({ sortierung: 'eingang_ab' })).toMatchObject({ sort_by: 'created_at', sort_order: 'desc' });
        expect(abfrage({ sortierung: 'termin_ab' })).toMatchObject({ sort_by: 'due_date', sort_order: 'desc' });
    });
});

describe('was am Filter steht', () => {
    it('nennt die Zahlen, die etwas zu sagen haben', () => {
        expect(statusOptionen({ [TaskStatus.Open]: 2, [TaskStatus.Approved]: 0, [ARCHIV]: 7 }).map((o) => o.label)).toEqual([
            'Alle laufenden', 'Zur Entscheidung (2)', 'In Abstimmung', 'Genehmigt', 'Abgelehnt', 'Archiv (7)',
        ]);
    });

    it('zeigt den eigenen Zeitraum als Text', () => {
        const label = (von: string, bis: string) => zeitraumOptionen({ zeitraum: 'eigener', von, bis }).find((o) => o.value === 'eigener')?.label;
        expect(label('2027-01-15', '2027-01-20')).toBe('15.01.2027 – 20.01.2027');
        expect(label('2027-01-15', '2027-01-15')).toBe('15.01.2027');
        expect(label('', '2027-01-20')).toBe('bis 20.01.2027');
        expect(zeitraumOptionen(OHNE_FILTER).some((o) => o.value === 'eigener')).toBe(false);
    });

    it('weiß, ob etwas die Liste einschränkt; die Reihenfolge und das Archiv tun es nicht', () => {
        expect(schraenktEin({ ...OHNE_FILTER, sortierung: 'eingang' })).toBe(false);
        expect(schraenktEin({ ...OHNE_FILTER, status: ARCHIV })).toBe(false);
        expect(schraenktEin({ ...OHNE_FILTER, status: ALLE, suche: ' 7a ' })).toBe(true);
        expect(schraenktEin({ ...OHNE_FILTER, zeitraum: 'heute' })).toBe(true);
    });
});
