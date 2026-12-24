import { describe, it, expect } from 'vitest';
import { TaskStatus } from '#lib/types/domain.ts';
import type { Task, TaskApproval } from '#lib/models/task.ts';
import { nachDringlichkeit, neuerKommentar, nichtErreicht, objectionReasons, objections, sinceLabel, waitingFor } from './inboxLogic';

// Mittwoch, 10.01.2024, mittags Ortszeit – weit weg von jeder Tagesgrenze.
const HEUTE = new Date(2024, 0, 10, 12, 0, 0);

function antrag(id: number, extra: Partial<Task> = {}): Task {
    return {
        id,
        title: `Antrag ${id}`,
        description: '',
        class: '',
        teacher_code: 'ABC',
        category: 'Unterrichtsgang',
        requestor_email: 'a@schule.test',
        status: TaskStatus.Open,
        created_at: '2024-01-01T08:00:00Z',
        due_date: null,
        schedule_matched: true,
        compliance_verified: true,
        pending_approvals: 0,
        ...extra,
    };
}

function freigabe(role: string, status: TaskStatus, extra: Partial<TaskApproval> = {}): TaskApproval {
    return { id: 1, task_id: 1, role, email: 'x@schule.test', status, created_at: '2024-01-05T08:00:00Z', ...extra };
}

describe('nachDringlichkeit', () => {
    it('ordnet nach Termin und lässt leere Gruppen weg', () => {
        const gruppen = nachDringlichkeit(
            [
                antrag(1, { due_date: '2024-01-20T00:00:00Z' }),
                antrag(2, { due_date: '2024-01-08T00:00:00Z' }),
                antrag(3, { due_date: '2024-01-12T00:00:00Z' }),
                antrag(4, { due_date: '2024-01-10T00:00:00Z' }),
            ],
            HEUTE,
        );
        expect(gruppen.map((g) => g.id)).toEqual(['verstrichen', 'woche', 'spaeter']);
        expect(gruppen[1].tasks.map((t) => t.id)).toEqual([4, 3]);
    });

    it('rechnet die 7-Tage-Grenze einschließlich', () => {
        const [woche, spaeter] = nachDringlichkeit(
            [antrag(1, { due_date: '2024-01-17T00:00:00Z' }), antrag(2, { due_date: '2024-01-18T00:00:00Z' })],
            HEUTE,
        );
        expect(woche.tasks.map((t) => t.id)).toEqual([1]);
        expect(spaeter.tasks.map((t) => t.id)).toEqual([2]);
    });

    it('stellt Anträge ohne Termin ans Ende', () => {
        const gruppen = nachDringlichkeit([antrag(1), antrag(2, { due_date: '2024-01-11T00:00:00Z' })], HEUTE);
        expect(gruppen.map((g) => g.id)).toEqual(['woche', 'ohne']);
    });
});

describe('waitingFor', () => {
    it('nennt die fehlenden Stellen und seit wann', () => {
        const task = antrag(1, {
            approvals: [
                freigabe('Zweigleitung', TaskStatus.PendingApproval, { created_at: '2024-01-05T08:00:00Z' }),
                freigabe('Hausmeister', TaskStatus.Approved),
                freigabe('Zweigleitung', TaskStatus.PendingApproval, { created_at: '2024-01-07T08:00:00Z' }),
            ],
        });
        expect(waitingFor(task, HEUTE)).toEqual({ stellen: ['Zweigleitung'], seitTagen: 5 });
    });

    it('meldet nichts, wenn alle geantwortet haben', () => {
        expect(waitingFor(antrag(1, { approvals: [freigabe('Technik', TaskStatus.Approved)] }), HEUTE)).toEqual({
            stellen: [],
            seitTagen: null,
        });
    });
});

describe('nichtErreicht', () => {
    it('nennt Stellen, deren Mail nicht ankam, solange ihre Antwort aussteht', () => {
        const task = antrag(1, {
            approvals: [
                freigabe('Hausmeister', TaskStatus.PendingApproval, { mail_abgelehnt: true }),
                freigabe('Technik', TaskStatus.Approved, { mail_abgelehnt: true }),
                freigabe('Presse', TaskStatus.PendingApproval),
            ],
        });
        expect(nichtErreicht(task).map((a) => a.role)).toEqual(['Hausmeister']);
        expect(nichtErreicht(antrag(2))).toEqual([]);
    });
});

describe('objections', () => {
    it('findet Einwände aus den Freigaben', () => {
        const task = antrag(1, {
            approvals: [freigabe('Zweigleitung', TaskStatus.Rejected), freigabe('Technik', TaskStatus.Approved)],
        });
        expect(objections(task)).toEqual(['Zweigleitung']);
    });

    // Die Migration 051 hat die alten Vermerke in Beteiligungen umgewandelt.
    it('liest keine Notizen mehr', () => {
        expect(objections(antrag(1, { internal_notes: 'Zweigleitung hat abgelehnt: zu kurzfristig' }))).toEqual([]);
    });

    it('nennt die Begründungen, wo es welche gibt', () => {
        const task = antrag(1, {
            approvals: [
                { ...freigabe('Zweigleitung', TaskStatus.Rejected), comment: 'zu kurzfristig' },
                freigabe('Technik', TaskStatus.Rejected),
            ],
        });
        expect(objectionReasons(task)).toEqual(['Zweigleitung: zu kurzfristig']);
    });
});

describe('sinceLabel', () => {
    it.each([
        [0, 'seit heute'],
        [1, 'seit gestern'],
        [5, 'seit 5 Tagen'],
    ])('%i Tage → %s', (tage, text) => expect(sinceLabel(tage)).toBe(text));
});

describe('neuerKommentar', () => {
    it('nennt, wer zuletzt geschrieben hat, solange die Schulleitung nicht reagiert hat', () => {
        const kommentar = (von?: string) => ({ art: 'kommentar' as const, von, text: 'Geht auch Raum 204?' });
        expect(neuerKommentar({ verlauf: [{ art: 'eingereicht' }, kommentar('Hausmeister')] })).toBe('Hausmeister');
        expect(neuerKommentar({ verlauf: [kommentar('Lehrkraft'), kommentar('Schulleitung')] })).toBeNull();
        expect(neuerKommentar({ verlauf: [kommentar('Lehrkraft'), { art: 'genehmigt' }] })).toBeNull();
        expect(neuerKommentar({ verlauf: [kommentar()] })).toBeNull();
        expect(neuerKommentar({})).toBeNull();
    });
});
