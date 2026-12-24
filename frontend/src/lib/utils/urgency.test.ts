import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '#lib/models/task.ts';
import { calculateUrgency, getUrgencyTag } from './urgency';

const antrag = (due_date: string | null, status = 'Open') => ({ status, due_date }) as unknown as Task;

describe('Wie dringend ein Antrag ist', () => {
    beforeEach(() => {
        vi.useFakeTimers();
        vi.setSystemTime(new Date('2024-01-10T00:00:00Z'));
    });
    afterEach(() => vi.useRealTimers());

    it.each([
        ['2024-01-08', 'past', -2, 'Termin war vor 2 Tagen', 'vorbei'],
        ['2024-01-09', 'past', -1, 'Termin war gestern', 'vorbei'],
        ['2024-01-10', 'critical', 0, 'Termin heute', 'heute'],
        ['2024-01-11', 'critical', 1, 'Termin morgen', 'morgen'],
        ['2024-01-12', 'warning', 2, 'In 2 Tagen', 'in 2 T.'],
        ['2024-01-13', 'warning', 3, 'In 3 Tagen', 'in 3 T.'],
        ['2024-01-14', 'info', 4, 'In 4 Tagen', 'in 4 T.'],
        ['2024-01-17', 'info', 7, 'In 7 Tagen', 'in 7 T.'],
        ['2024-01-18', 'normal', null, '', ''],
    ])('Termin am %s: %s', (tag, level, daysUntil, message, kurz) => {
        for (const status of ['Open', 'PendingApproval']) {
            expect(calculateUrgency(antrag(`${tag}T00:00:00Z`, status))).toEqual({ level, daysUntil, message });
            expect(getUrgencyTag(antrag(`${tag}T00:00:00Z`, status))).toBe(kurz);
        }
    });

    it.each([
        ['ohne Termin', antrag(null)],
        ['genehmigt', antrag('2024-01-10T00:00:00Z', 'Approved')],
        ['abgelehnt', antrag('2024-01-10T00:00:00Z', 'Rejected')],
    ])('nicht dringend: %s', (_, task) => {
        expect(calculateUrgency(task).level).toBe('normal');
        expect(getUrgencyTag(task)).toBe('');
    });
});
