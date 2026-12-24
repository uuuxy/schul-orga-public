import { describe, expect, it } from 'vitest';
import { dateienDazu } from './upload';

const datei = (name: string, type = 'application/pdf', bytes = 10) => new File(['x'.repeat(bytes)], name, { type });
const namen = (dateien: File[]) => dateien.map((d) => d.name);

describe('dateienDazu', () => {
    it('nimmt neue dazu, dieselbe nicht doppelt', () => {
        const plan = datei('plan.pdf');
        const { dateien, meldung } = dateienDazu([plan], [datei('plan.pdf'), datei('foto.jpg', 'image/jpeg')], 5);
        expect(namen(dateien)).toEqual(['plan.pdf', 'foto.jpg']);
        expect(meldung).toBe('');
    });

    it('nennt, was nicht geht, und behält den Rest', () => {
        const { dateien, meldung } = dateienDazu([], [datei('start.exe', 'application/x-msdownload'), datei('plan.pdf')], 5);
        expect(namen(dateien)).toEqual(['plan.pdf']);
        expect(meldung).toBe('„start.exe“ geht nicht: Erlaubt sind PDF, Bilder, Text und Office-Dateien (docx, xlsx, pptx).');
    });

    it('weist zu große Dateien ab', () => {
        const { dateien, meldung } = dateienDazu([], [datei('film.pdf', 'application/pdf', 10 * 1024 * 1024 + 1)], 5);
        expect(dateien).toEqual([]);
        expect(meldung).toBe('„film.pdf“ ist zu groß, höchstens 10 MB.');
    });

    it('erkennt Office-Dateien an der Endung, wenn der Computer ihren Typ nicht kennt', () => {
        expect(namen(dateienDazu([], [datei('Plan.DOCX', ''), datei('alt.doc', '')], 5).dateien)).toEqual(['Plan.DOCX']);
    });

    it('hört auf, wenn kein Platz mehr ist', () => {
        const { dateien, meldung } = dateienDazu([datei('a.pdf')], [datei('b.pdf'), datei('c.pdf')], 2);
        expect(namen(dateien)).toEqual(['a.pdf', 'b.pdf']);
        expect(meldung).toBe('Höchstens 5 Anhänge je Antrag.');
    });
});
