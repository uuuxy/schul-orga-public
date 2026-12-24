import { describe, it, expect } from 'vitest';
import { TaskStatus } from '#lib/types/domain.ts';
import type { Beteiligung, Recht } from '#lib/models/task.ts';
import { freigabeLage } from './freigabeLage';

const b = (status: Beteiligung['status'], kommentar?: string): Beteiligung => ({ id: 1, stelle: 'Hausmeister', status, kommentar });
const antrag = (status: TaskStatus, ...darf: Recht[]) => ({ status, darf });

// Antworten geht, solange der Server es erlaubt (Recht „antworten“: bis zur Entscheidung, auch
// noch einmal anders); danach ist eine offene Antwort nicht mehr nötig.
describe('freigabeLage', () => {
    it('lässt antworten und zeigt die Antwort, solange die Stelle antworten darf', () => {
        expect(freigabeLage(b('PendingApproval'), antrag(TaskStatus.PendingApproval, 'sehen', 'antworten'))).toEqual({ art: 'antworten' });
        expect(freigabeLage(b('Rejected', 'Halle belegt'), antrag(TaskStatus.Open, 'sehen', 'antworten'))).toEqual({
            art: 'beantwortet', text: 'Sie haben einen Einwand erhoben: „Halle belegt“',
        });
        expect(freigabeLage(b('Approved'), antrag(TaskStatus.Open, 'sehen', 'antworten'))).toEqual({ art: 'beantwortet', text: 'Sie haben zugestimmt.' });
    });

    it('lässt ohne das Recht nicht antworten, auch wenn der Stand offen aussieht', () => {
        expect(freigabeLage(b('PendingApproval'), antrag(TaskStatus.PendingApproval, 'sehen')).art).toBe('hinweis');
        expect(freigabeLage(b('PendingApproval'), { status: TaskStatus.Open }).art).toBe('hinweis');
    });

    it('sagt nach der Entscheidung, wie es ausging und ob die Antwort noch nötig war', () => {
        expect(freigabeLage(b('PendingApproval'), antrag(TaskStatus.Approved, 'sehen'))).toEqual({
            art: 'hinweis', text: 'Die Schulleitung hat den Antrag genehmigt. Ihre Antwort ist nicht mehr nötig.',
        });
        expect(freigabeLage(b('Approved', 'passt'), antrag(TaskStatus.Rejected, 'sehen'))).toEqual({
            art: 'hinweis', text: 'Die Schulleitung hat den Antrag abgelehnt. Sie haben zugestimmt: „passt“',
        });
        expect(freigabeLage(b('Notified'), antrag(TaskStatus.Withdrawn, 'sehen'))).toEqual({ art: 'hinweis', text: 'Die Lehrkraft hat den Antrag zurückgezogen.' });
    });

    it('verlangt keine Antwort, wenn die Stelle den Antrag nur zur Kenntnis bekommt', () => {
        expect(freigabeLage(b('Notified'), antrag(TaskStatus.PendingApproval, 'sehen'))).toEqual({
            art: 'hinweis', text: 'Sie bekommen diesen Antrag zur Kenntnis. Eine Antwort ist nicht nötig.',
        });
    });
});
