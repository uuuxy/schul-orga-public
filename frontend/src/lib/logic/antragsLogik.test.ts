import { describe, expect, it } from 'vitest';
import type { AntragFormular } from '#lib/models/task.ts';
import { AntragsLogik } from './antragsLogik.svelte';

const gespeichert = (mehr: Partial<AntragFormular>): AntragFormular => ({
    id: 7,
    category: 'Sonstiges',
    title: 'Titel',
    description: 'Text',
    class: '7G, 7R',
    due_date: '2027-03-01T00:00:00Z',
    details: '',
    teacher_code: 'MUE',
    requestor_email: 'mueller@schule.test',
    schedule_matched: false,
    compliance_verified: false,
    attachments: [],
    ...mehr,
});
const angaben = (form: AntragsLogik) => JSON.parse(form.payload().details ?? '{}');

describe('AntragsLogik', () => {
    it('schickt einen Antrag ohne eigenes Formular mit Titel, Klasse, Datum und Beschreibung', () => {
        const form = new AntragsLogik('Sonstiges');
        form.titel = 'Projekttag';
        form.klasse = ' 7G ';
        form.datum = '2027-03-01';
        form.beschreibung = 'Wasser';
        expect(form.payload()).toEqual({
            title: 'Projekttag',
            description: 'Wasser',
            class: '7G',
            category: 'Sonstiges',
            due_date: '2027-03-01T00:00:00Z',
            details: undefined,
            schedule_matched: false,
            compliance_verified: false,
        });
    });

    it('lässt das Datum weg, wenn keins gewählt ist', () => {
        expect(new AntragsLogik('Sonstiges').payload().due_date).toBeUndefined();
    });

    // Der Titel folgt aus den Angaben, wo das Formular ihn nicht abfragt.
    it.each([
        ['Tagesexkursion', { destination: 'Mainz' }, 'Tagesexkursion: Mainz'],
        ['Weihnachtsfeier', {}, 'Weihnachtsfeier'],
        ['Raumänderung', { new_room_type: 'Fachraum', new_room_name: '' }, 'Raumänderung: Fachraum'],
        ['Raumänderung', { new_room_type: 'Fachraum', new_room_name: 'PH2' }, 'Raumänderung: PH2'],
        ['Mitteilung an die Planung', { konferenz_type: 'Klassenkonferenz', konferenz_details: '7b', single_hour: '3' }, 'Klassenkonferenz: 7b (3. Stunde)'],
        ['Mitteilung an die Planung', { mitteilung_type: 'keine_vertretung', is_single_hour: false, start_hour: '1', end_hour: '2' }, 'Keine Vertretung: 1.–2. Stunde'],
        ['Unterrichtsbesuch', { liv_name: 'A. Klein', visit_mode: 'staatsexamen' }, 'Staatsexamen: A. Klein'],
    ])('%s: Titel %#', (art, eingaben, titel) => {
        const form = new AntragsLogik(art);
        Object.assign(form.angaben, eingaben);
        expect(form.payload().title).toBe(titel);
    });

    it('steht ohne Klasse für die ganze Schule, wo das geht, und zeigt sie beim Bearbeiten als leeres Feld', () => {
        expect(new AntragsLogik('Veranstaltung').payload().class).toBe('Schulveranstaltung');
        expect(new AntragsLogik('Mitteilung an die Planung').payload().class).toBe('');
        expect(new AntragsLogik('Tagesexkursion').payload().class).toBe('');
        const form = new AntragsLogik('Veranstaltung', gespeichert({ category: 'Veranstaltung', class: 'Schulveranstaltung' }));
        expect(form.klasse).toBe('');
        expect(form.payload().class).toBe('Schulveranstaltung');
    });

    it('öffnet einen gespeicherten Antrag und schickt ihn unverändert zurück, auch Angaben, die das Formular nicht kennt', () => {
        const details = { is_single_hour: true, single_hour: '3', start_hour: '', end_hour: '', new_room_type: 'Klassenraum', new_room_name: 'R5', reason: 'Beamer', von_frueher: 'bleibt' };
        const form = new AntragsLogik('Raumänderung', gespeichert({ category: 'Raumänderung', details: JSON.stringify(details) }));
        expect([form.antragId, form.klasse, form.datum]).toEqual([7, '7G, 7R', '2027-03-01']);
        expect(angaben(form)).toEqual(details);
    });

    it('ergänzt, was einem älteren Antrag fehlt, und beginnt bei unlesbaren Angaben leer', () => {
        const alt = new AntragsLogik('Weihnachtsfeier', gespeichert({ category: 'Weihnachtsfeier', details: '{"room":"R5"}' }));
        expect(angaben(alt)).toEqual({ is_single_hour: true, single_hour: '', start_hour: '', end_hour: '', room: 'R5' });
        const kaputt = new AntragsLogik('Weihnachtsfeier', gespeichert({ category: 'Weihnachtsfeier', details: '{kaputt' }));
        expect(angaben(kaputt).room).toBe('');
    });

    it('gibt jedem Formular eigene leere Angaben', () => {
        const erstes = new AntragsLogik('Unterrichtsbesuch');
        (erstes.angaben as { mentor: { name: string } }).mentor.name = 'Groß';
        expect(angaben(new AntragsLogik('Unterrichtsbesuch')).mentor.name).toBe('');
    });
});
