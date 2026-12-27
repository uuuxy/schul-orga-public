import { describe, expect, it } from 'vitest';
import type { AntragFormular, Attachment } from '#lib/models/task.ts';
import { gespeichert } from '../../test/antrag';
import { AntragsLogik } from './antragsLogik.svelte';

const raum = { is_single_hour: true, single_hour: '3', start_hour: '', end_hour: '', new_room_type: 'Fachraum', new_room_name: 'PH1', reason: 'Beamer' };
const antrag = (angaben: object, mehr: Partial<AntragFormular> = {}) =>
    gespeichert({ category: 'Raumänderung', title: 'Raumänderung: PH1', details: JSON.stringify({ ...raum, ...angaben }), ...mehr });
const angaben = (form: AntragsLogik) => JSON.parse(form.payload().details ?? '{}');
const anhang = (id: number) => ({ id, filename: `${id}.pdf` }) as Attachment;

describe('Zwei ändern denselben Antrag', () => {
    it('übernimmt, was hier unberührt ist, und lässt eigene Eingaben stehen', () => {
        const form = new AntragsLogik('Raumänderung', antrag({}));
        Object.assign(form.angaben, { reason: 'Beamer und Ton' });
        const geaendert = form.uebernehmen(antrag({ new_room_name: 'PH2' }, { due_date: '2027-03-08T00:00:00Z', title: 'Raumänderung: PH2', fassung: 1 }));

        expect(geaendert).toEqual(['Termin', 'Neuer Raum']);
        expect(form.datum).toBe('2027-03-08');
        expect(angaben(form)).toEqual({ ...raum, new_room_name: 'PH2', reason: 'Beamer und Ton' });
        expect(form.payload()).toMatchObject({ title: 'Raumänderung: PH2', fassung: 1 });
    });

    it('behält die eigene Eingabe auch dort, wo beide dasselbe Feld geändert haben', () => {
        const form = new AntragsLogik('Sonstiges', gespeichert());
        form.titel = 'Mein Titel';
        expect(form.uebernehmen(gespeichert({ title: 'Anderer Titel', class: '8R', fassung: 1 }))).toEqual(['Titel', 'Klasse']);
        expect([form.titel, form.klasse]).toEqual(['Mein Titel', '8R']);
    });

    it('setzt die Zeit nicht aus zwei Fassungen zusammen', () => {
        const form = new AntragsLogik('Raumänderung', antrag({}));
        Object.assign(form.angaben, { single_hour: '5' });
        expect(form.uebernehmen(antrag({ is_single_hour: false, start_hour: '3', end_hour: '4' }, { fassung: 1 }))).toEqual(['Zeit']);
        expect(angaben(form)).toEqual({ ...raum, single_hour: '5' });
    });

    it('geht auch in verschachtelte Angaben hinein', () => {
        const besuch = (mentor: object) => gespeichert({ category: 'Unterrichtsbesuch', details: JSON.stringify({ liv_name: 'A. Klein', mentor }) });
        const form = new AntragsLogik('Unterrichtsbesuch', besuch({ name: 'Groß', stunde: '1' }));
        (form.angaben as { mentor: { name: string } }).mentor.name = 'Berg';
        form.uebernehmen(besuch({ name: 'Groß', stunde: '2' }));
        expect(angaben(form).mentor).toEqual({ name: 'Berg', stunde: '2' });
    });

    it('führt die Anhänge zusammen: Weg bleibt weg, Neues kommt dazu', () => {
        const form = new AntragsLogik('Sonstiges', gespeichert({ attachments: [anhang(1), anhang(2), anhang(3)] }));
        form.vorhandeneAnhaenge = form.vorhandeneAnhaenge.filter((a) => a.id !== 1);
        expect(form.uebernehmen(gespeichert({ attachments: [anhang(1), anhang(3), anhang(4)], fassung: 1 }))).toEqual(['Anhänge']);
        expect(form.vorhandeneAnhaenge.map((a) => a.id)).toEqual([3, 4]);
    });
});
