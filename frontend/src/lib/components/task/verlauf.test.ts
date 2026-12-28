import { describe, it, expect } from 'vitest';
import { TaskStatus } from '#lib/types/domain.ts';
import type { Ereignis } from '#lib/models/task.ts';
import { abDerEntscheidung, buildTimeline } from './verlauf';

const e = (art: Ereignis['art'], extra: Partial<Ereignis> = {}): Ereignis => ({ art, zeit: '2024-01-05T08:00:00Z', ...extra });
const zeilen = (status: TaskStatus, verlauf: Ereignis[]) =>
    buildTimeline({ status, verlauf }).map((s) => [s.titel, s.text ?? '', s.zustand].join(' · '));

describe('buildTimeline', () => {
    it('zeigt, was geschehen ist, und am Ende die offene Entscheidung', () => {
        expect(
            zeilen(TaskStatus.PendingApproval, [
                e('eingereicht'),
                e('angefragt', { stelle: 'Zweigleitung' }),
                e('angefragt', { stelle: 'Hausmeister' }),
                e('einwand', { stelle: 'Hausmeister', text: 'Halle belegt' }),
            ]),
        ).toEqual([
            'Eingereicht ·  · erledigt',
            'Zweigleitung · angefragt, Antwort steht aus · offen',
            'Hausmeister · angefragt · info',
            'Hausmeister · Einwand: Halle belegt · einwand',
            'Schulleitung · entscheidet, sobald alle Stellen geantwortet haben · offen',
        ]);
    });

    // Vorher löschte Wiederöffnen die Antworten, und der Verlauf begann von vorn.
    it('behält nach Umentscheiden und Wiederöffnen alles, was geschehen ist', () => {
        expect(
            zeilen(TaskStatus.Open, [
                e('eingereicht'),
                e('angefragt', { stelle: 'Technik' }),
                e('zugestimmt', { stelle: 'Technik', text: 'Beamer steht bereit' }),
                e('genehmigt'),
                e('abgelehnt', { text: 'Termin geplatzt' }),
                e('wieder_geoeffnet'),
                e('genehmigt'),
                e('wieder_geoeffnet'),
                e('geaendert', { text: 'Titel, 1 neuer Anhang' }),
            ]),
        ).toEqual([
            'Eingereicht ·  · erledigt',
            'Technik · angefragt · info',
            'Technik · hat zugestimmt: Beamer steht bereit · erledigt',
            'Schulleitung · genehmigt · erledigt',
            'Schulleitung · doch abgelehnt: Termin geplatzt · einwand',
            'Schulleitung · wieder geöffnet · info',
            'Schulleitung · genehmigt · erledigt',
            'Schulleitung · wieder geöffnet · info',
            'Geändert · Titel, 1 neuer Anhang · info',
            'Schulleitung · Entscheidung ausstehend · aktuell',
        ]);
    });

    // Seit Lehrkräfte ihren Antrag ändern, sagt der Verlauf, wer geändert hat; Altdaten ohne Angabe
    // bleiben „Geändert“.
    it('nennt, wer geändert hat', () => {
        expect(
            zeilen(TaskStatus.Open, [
                e('geaendert', { text: 'Termin, Angaben', von: 'Lehrkraft' }),
                e('geaendert', { text: 'Titel', von: 'Schulleitung' }),
            ]).slice(0, 2),
        ).toEqual(['Lehrkraft · geändert: Termin, Angaben · info', 'Schulleitung · geändert: Titel · info']);
    });

    it('braucht nach der Entscheidung keine Antwort mehr', () => {
        expect(
            zeilen(TaskStatus.Withdrawn, [e('eingereicht'), e('angefragt', { stelle: 'Zweigleitung' }), e('zurueckgezogen')]),
        ).toEqual([
            'Eingereicht ·  · erledigt',
            'Zweigleitung · angefragt, Antwort nicht mehr nötig · info',
            'Zurückgezogen · von der Lehrkraft · info',
        ]);
    });

    it('wartet nicht auf eine Stelle, die nicht mehr beteiligt ist, wohl aber auf ihre neue Anfrage', () => {
        const schritte = zeilen(TaskStatus.PendingApproval, [
            e('eingereicht'),
            e('angefragt', { stelle: 'Technik' }),
            e('stelle_entfernt', { stelle: 'Technik' }),
            e('informiert', { stelle: 'Presse' }),
            e('angefragt', { stelle: 'Technik' }),
        ]);
        expect(schritte.slice(1, 5)).toEqual([
            'Technik · angefragt · info',
            'Technik · nicht mehr beteiligt · info',
            'Presse · wurde informiert · info',
            'Technik · angefragt, Antwort steht aus · offen',
        ]);
    });

    it('zeigt, von wem ein Kommentar kommt, ohne dass er eine offene Anfrage beantwortet', () => {
        expect(
            zeilen(TaskStatus.PendingApproval, [
                e('eingereicht'),
                e('angefragt', { stelle: 'Technik' }),
                e('kommentar', { text: 'Bitte den Beamer in Raum 204 prüfen.' }),
                e('kommentar', { von: 'Technik', text: 'Bis wann?' }),
            ]),
        ).toEqual([
            'Eingereicht ·  · erledigt',
            'Technik · angefragt, Antwort steht aus · offen',
            'Schulleitung · Kommentar: Bitte den Beamer in Raum 204 prüfen. · kommentar',
            'Technik · Kommentar: Bis wann? · kommentar',
            'Schulleitung · entscheidet, sobald alle Stellen geantwortet haben · offen',
        ]);
    });

    it('übernimmt die Zeit des Ereignisses, auch wenn sie bei Altdaten fehlt', () => {
        const schritte = buildTimeline({
            status: TaskStatus.Rejected,
            verlauf: [e('eingereicht', { zeit: '2024-01-01T08:00:00Z' }), e('einwand', { stelle: 'Zweigleitung', zeit: undefined })],
        });
        expect(schritte.map((s) => s.zeit)).toEqual(['2024-01-01T08:00:00Z', undefined]);
    });
});

describe('abDerEntscheidung', () => {
    it('zeigt die letzte Entscheidung mit Begründung und was danach kam', () => {
        const verlauf = [
            e('eingereicht'),
            e('genehmigt'),
            e('wieder_geoeffnet'),
            e('abgelehnt', { text: 'Halle belegt' }),
            e('kommentar', { von: 'WEB', text: 'Schade' }),
        ];
        expect(abDerEntscheidung({ status: TaskStatus.Rejected, verlauf }).map((s) => s.text)).toEqual(['abgelehnt: Halle belegt', 'Kommentar: Schade']);
    });
    it('zeigt alles, wo keine Entscheidung aufgezeichnet ist', () => {
        expect(abDerEntscheidung({ status: TaskStatus.Approved, verlauf: [e('eingereicht')] })).toHaveLength(1);
    });
});
