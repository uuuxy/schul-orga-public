import { beforeEach, describe, expect, it, vi } from 'vitest';
import { taskService } from './taskService';
import { apiClient } from './client';

describe('taskService.list', () => {
    beforeEach(() => void vi.restoreAllMocks());

    async function adresse(...angaben: Parameters<typeof taskService.list>): Promise<string> {
        const get = vi.spyOn(apiClient, 'get').mockResolvedValue({});
        await taskService.list(...angaben);
        return get.mock.lastCall![0];
    }

    it('schickt nur, was gesetzt ist', async () => {
        expect(await adresse(1, 50)).toBe('/tasks?page=1&limit=50');
        expect(await adresse(2, 50, { archiv: false, status: undefined, q: '', skip_counts: true })).toBe('/tasks?page=2&limit=50&skip_counts=true');
    });

    it('schickt Archiv, Suche, Zeitraum und Reihenfolge mit', async () => {
        const filter = { archiv: true, q: 'Müller & Co', date_from: '2027-01-01', date_to: '2027-01-31', sort_by: 'due_date', sort_order: 'desc' };
        const adr = new URL(await adresse(1, 50, filter), 'http://localhost');
        expect(Object.fromEntries(adr.searchParams)).toMatchObject({ archiv: 'true', q: 'Müller & Co', date_from: '2027-01-01', date_to: '2027-01-31', sort_by: 'due_date', sort_order: 'desc' });
    });
});
