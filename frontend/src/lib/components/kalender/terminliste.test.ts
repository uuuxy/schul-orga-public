// Die Liste der Schultermine unter „Mein Zweig“ und „Termine nach Zweig“.
import { describe, expect, it } from 'vitest';
import type { Termin } from '#lib/api/termine.ts';
import { TaskStatus } from '#lib/types/domain.ts';
import { abHeute, inZweigen, nachMonat, terminText } from './terminliste';

const termin = (angaben: Partial<Termin>): Termin => ({
    id: 1, title: 'Museum', category: 'Tagesexkursion', class: '7G1', due_date: '2027-01-15T00:00:00Z',
    status: TaskStatus.Approved, teacher_code: 'MUE', begleitung: '', zweige: ['gymnasium'], ...angaben,
});

describe('terminliste', () => {
    it('zeigt die gewählten Zweige und was die ganze Schule betrifft', () => {
        const termine = [
            termin({ id: 1 }),
            termin({ id: 2, class: '5a, 7R1', zweige: ['unterstufe', 'realschule'] }),
            termin({ id: 3, class: '', zweige: [] }),
            termin({ id: 4, class: 'AG Theater', zweige: [] }),
        ];
        const ids = (gewaehlt: string[]) => inZweigen(termine, gewaehlt).map((t) => t.id);
        expect(ids([])).toEqual([1, 2, 3, 4]);
        expect(ids(['realschule'])).toEqual([2, 3]);
        expect(ids(['gymnasium', 'unterstufe'])).toEqual([1, 2, 3]);
    });

    it('beginnt mit dem heutigen Tag', () => {
        const termine = ['2027-01-14', '2027-01-15', '2027-01-16'].map((tag, id) => termin({ id, due_date: `${tag}T00:00:00Z` }));
        expect(abHeute(termine, '2027-01-15').map((t) => t.id)).toEqual([1, 2]);
    });

    it('ordnet nach Monaten, auch am Monatsersten', () => {
        const monate = nachMonat([
            termin({ due_date: '2027-01-31T00:00:00Z' }), termin({ due_date: '2027-02-01T00:00:00Z' }), termin({ due_date: '2028-02-01T00:00:00Z' }),
        ]);
        expect(monate.map((m) => [m.monat, m.termine.length])).toEqual([['Januar 2027', 1], ['Februar 2027', 1], ['Februar 2028', 1]]);
    });

    it('nennt Klassen, Art, Verantwortliche und ob noch zu entscheiden ist', () => {
        expect(terminText(termin({}))).toBe('7G1 · Tagesexkursion · MUE');
        expect(terminText(termin({ class: '', category: 'Veranstaltung', begleitung: ' WEB ', status: TaskStatus.PendingApproval }))).toBe(
            'ganze Schule · Veranstaltung · MUE, Begleitung: WEB · noch nicht entschieden',
        );
    });
});
