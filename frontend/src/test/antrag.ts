/** antrag.ts – ein gespeicherter Antrag, wie ihn das Formular beim Bearbeiten bekommt, für Vitest. */
import type { AntragFormular } from '#lib/models/task.ts';

export const gespeichert = (mehr: Partial<AntragFormular> = {}): AntragFormular => ({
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
    fassung: 0,
    ...mehr,
});
