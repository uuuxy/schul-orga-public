/**
 * task.core.ts – was das Formular schickt und wie ein Stand heißt. Was der Server liefert, steht in
 * api.gen.ts.
 */
import type { TaskStatus } from '#lib/types/domain.ts';

/** Was das Formular schickt; wer es schickt, weiß der Server aus der Anmeldung. */
export interface CreateTaskPayload {
    title: string;
    description: string;
    class: string;
    category: string;
    details?: string;
    due_date?: string;
    attachments?: { id: number }[];
    /** Beim Einreichen: dieselbe Nummer bei jedem Versuch (antragSenden). */
    einreichung?: string;
    /** Beim Bearbeiten: die Fassung, mit der das Formular begann. */
    fassung?: number;
    schedule_matched?: boolean;
    compliance_verified?: boolean;
}

export const STATUS_LABELS: Record<TaskStatus, string> = {
    Open: 'Zur Entscheidung',
    Approved: 'Genehmigt',
    Rejected: 'Abgelehnt',
    PendingApproval: 'In Abstimmung',
    Notified: 'Benachrichtigt',
    Withdrawn: 'Zurückgezogen',
};
