/**
 * taskService.ts – Service-Schicht für Aufgaben-API-Aufrufe.
 */
import { alsFormular, apiClient } from './client'

import type { Aehnliche, Antragsliste, Eingereicht, Mailstau, Sammelantwort, Stelle } from '../models/api.gen'
import type { AntragFuerBeteiligte, Category, CreateTaskPayload, Task, TaskApproval, TaskStatus } from '../models/task'

/** Was die Antragsliste einschränkt und ordnet (Backend: domain.TaskFilter). */
export interface TaskFilterParams {
    archiv?: boolean;
    status?: string;
    q?: string;
    date_from?: string;
    date_to?: string;
    sort_by?: string;
    sort_order?: string;
    category?: string;
    skip_counts?: boolean;
}

type Gesehen = Pick<Task, 'id' | 'status'>;

export const taskService = {
    list: (page: number, limit: number, filter: TaskFilterParams = {}, signal?: AbortSignal): Promise<Antragsliste> => {
        const params = new URLSearchParams({ page: String(page), limit: String(limit) });
        for (const [name, wert] of Object.entries(filter)) {
            if (wert) params.set(name, String(wert));
        }
        return apiClient.get(`/tasks?${params}`, { signal });
    },

    /** Ein Antrag mit allem, was die Schulleitung sieht. */
    get: (id: number, signal?: AbortSignal): Promise<Task> => apiClient.get(`/tasks/${id}`, { signal }),

    /** Die eigenen Anträge der angemeldeten Lehrkraft („Meine Anträge"). */
    listMine: (signal?: AbortSignal): Promise<AntragFuerBeteiligte[]> => apiClient.get('/tasks/mine', { signal }),

    /** Eigenen, noch nicht entschiedenen Antrag zurückziehen. */
    withdraw: (id: number): Promise<void> => apiClient.post(`/tasks/${id}/withdraw`, {}),

    /** Entscheidet oder öffnet wieder. Mit geht, wie der Antrag gerade auf dem Bildschirm steht: Hat
     *  inzwischen jemand anderes entschieden, lehnt der Server ab (409), statt es zu überschreiben. */
    updateStatus: async ({ id, status: bisher }: Gesehen, status: TaskStatus, reason?: string): Promise<void> => {
        await apiClient.patch(`/tasks/${id}/status`, { bisher, status, reason })
    },

    /** Dasselbe für mehrere. Die Antwort nennt, welche inzwischen anders dastehen und so bleiben. */
    updateStatusBulk: (antraege: Gesehen[], status: TaskStatus, reason?: string): Promise<Sammelantwort> =>
        apiClient.post('/tasks/status', { antraege: Object.fromEntries(antraege.map((a) => [a.id, a.status])), status, reason }),

    create: (payload: CreateTaskPayload): Promise<Eingereicht> => apiClient.post('/tasks', payload),

    uploadAttachment: (datei: File): Promise<{ id: number; url: string }> => apiClient.post('/attachments/upload', alsFormular(datei)),

    archive: async (id: number): Promise<void> => {
        await apiClient.post(`/tasks/${id}/archive`, {})
    },

    archiveBulk: (ids: number[]): Promise<Sammelantwort> => apiClient.post('/tasks/archive', { ids }),

    unarchive: async (id: number): Promise<void> => {
        await apiClient.post(`/tasks/${id}/unarchive`, {})
    },

    listCategories: (signal?: AbortSignal): Promise<Category[]> => apiClient.get('/categories', { signal }),

    /** Stellen und Zweige mit Person und Vertretung (Einstellungen → Abteilungen). */
    stellen: (): Promise<Stelle[]> => apiClient.get('/stellen'),

    /** Wie viele E-Mails liegen geblieben sind, weil gerade keine hinausgeht. */
    mailstau: (): Promise<Mailstau> => apiClient.get('/mailversand'),

    checkDuplicates: (task: Partial<CreateTaskPayload>): Promise<Aehnliche> =>
        apiClient.post('/tasks/check-duplicates', task),

    // Die beteiligten Stellen
    getApprovals: (taskId: number): Promise<TaskApproval[]> =>
        apiClient.get(`/tasks/${taskId}/approvals`),

    /** Beteiligt eine Stelle oder die Leitung eines Zweigs. */
    requestApproval: (taskId: number, stelle: string): Promise<void> => apiClient.post(`/tasks/${taskId}/approvals`, { stelle }),

    deleteApproval: (taskId: number, role: string): Promise<void> =>
        apiClient.delete(`/tasks/${taskId}/approvals/${encodeURIComponent(role)}`),
}
