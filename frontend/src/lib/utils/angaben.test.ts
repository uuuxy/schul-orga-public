import { describe, expect, it } from 'vitest';
import { angabenAus } from './angaben';

const zeilen = (category: string, details: object | string, description = '') =>
    angabenAus({ category, description, details: typeof details === 'string' ? details : JSON.stringify(details) }).map((a) => `${a.label}: ${a.wert}`);

describe('angabenAus', () => {
    it('zeigt eine Tagesexkursion in der Reihenfolge des Formulars, Leeres nicht', () => {
        expect(
            zeilen('Tagesexkursion', {
                destination: 'Mainz', school_hours: '1-6', start_time: '08:00', end_time: '13:15', transport: 'Bahn', cost: '12,50',
                companions: '', pedagogical_goal: 'Gutenberg', notes: '',
            }, 'Mit Führung'),
        ).toEqual(['Zielort: Mainz', 'Zeit: 1.–6. Stunde, 08:00–13:15 Uhr', 'Verkehrsmittel: Bahn', 'Kosten: 12,50 €', 'Pädagogisches Ziel: Gutenberg', 'Beschreibung: Mit Führung']);
    });

    it('fasst die Ausstattung einer Veranstaltung zusammen', () => {
        expect(
            zeilen('Veranstaltung', {
                location: 'Sonstiges', location_other: 'Stadthalle', time_start: '18:00', time_end: '20:00', press_needed: true,
                resources: { chairs: 80, microphones: '2', beamer: true, smartboard: false, laptop_audio: 'video_audio', other: 'Pult' },
            }),
        ).toEqual(['Ort: Stadthalle', 'Zeit: 18:00–20:00 Uhr', 'Presse: soll informiert werden', 'Ausstattung: 80 Stühle, 2 Mikrofone, Beamer, Laptop (Bild und Ton), Pult']);
        expect(zeilen('Veranstaltung', { location: 'Aula', resources: { chairs: '', laptop_audio: 'none' } })).toEqual(['Ort: Aula']);
    });

    it('liest Weihnachtsfeier und Raumänderung', () => {
        expect(zeilen('Weihnachtsfeier', { is_single_hour: true, single_hour: '6', room: 'Aula' })).toEqual(['Zeit: 6. Stunde', 'Raum: Aula']);
        expect(
            zeilen('Raumänderung', { is_single_hour: false, start_hour: '3', end_hour: '4', new_room_type: 'Fachraum', new_room_name: 'PH2', reason: 'Versuch' }),
        ).toEqual(['Zeit: 3.–4. Stunde', 'Neuer Raum: PH2 (Fachraum)', 'Grund: Versuch']);
    });

    it('unterscheidet bei der Mitteilung an die Planung, worum gebeten wird', () => {
        expect(zeilen('Mitteilung an die Planung', { mitteilung_type: 'bitte_planen', is_single_hour: true, single_hour: '7', konferenz_type: 'Klassenkonferenz', konferenz_details: '7b', keine_vertretung_grund: 'alt' }))
            .toEqual(['Bitte: einplanen', 'Zeit: 7. Stunde', 'Anlass: Klassenkonferenz: 7b']);
        expect(zeilen('Mitteilung an die Planung', { mitteilung_type: 'keine_vertretung', is_single_hour: true, single_hour: '2', konferenz_type: 'Notenkonferenz', keine_vertretung_grund: 'Die Klasse schreibt eine Arbeit' }))
            .toEqual(['Bitte: keine Vertretung', 'Zeit: 2. Stunde', 'Grund: Die Klasse schreibt eine Arbeit']);
    });

    it('nennt beim Unterrichtsbesuch jede Person und jeden Raum mit der Stunde', () => {
        expect(
            zeilen('Unterrichtsbesuch', {
                visit_mode: 'staatsexamen', ub_type: 'ausserplanmaessig', liv_name: 'A. Klein', liv: { name: '', stunde: '3' }, ub_stunde: '3', classroom: 'R101',
                mentor: { name: 'B. Groß', stunde: '4' }, additional_teacher: { name: '', stunde: '' }, besprechungsraum: 'R7', besprechung_stunde: '4',
                hausmeister_informiert: 'ja', bemerkungen: '',
            }),
        ).toEqual([
            'Anlass: Staatsexamen, außerplanmäßig', 'LiV: A. Klein (3. Stunde)', 'Zeit: 3. Stunde', 'Unterrichtsraum: R101',
            'Mentorin oder Mentor: B. Groß (4. Stunde)', 'Besprechung: R7 (4. Stunde)', 'Hausmeister und Technik: sind informiert',
        ]);
    });

    it('zeigt andere Arten und unlesbare Angaben mit ihrer Beschreibung', () => {
        expect(zeilen('Sonstiges', '', 'Nur Text')).toEqual(['Beschreibung: Nur Text']);
        expect(zeilen('Weihnachtsfeier', '{kaputt', 'Text')).toEqual(['Beschreibung: Text']);
        expect(zeilen('Tagesexkursion', '', '')).toEqual([]);
    });
});
