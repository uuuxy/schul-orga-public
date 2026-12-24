/**
 * freigabeLage.ts – Was eine Stelle zu ihrer Beteiligung an einem Antrag sieht: ob sie
 * antworten kann, was sie geantwortet hat, oder warum keine Antwort mehr nötig ist. Ob sie
 * antworten kann, sagt der Server (Recht „antworten“, bis zur Entscheidung, auch noch einmal
 * anders); der Stand liefert nur die Erklärung, warum nicht (Schritt 8).
 */
import { TaskStatus } from '#lib/types/domain.ts';
import type { Beteiligung, Task } from '#lib/models/task.ts';

export type Lage =
    | { art: 'antworten' }
    | { art: 'beantwortet'; text: string }
    | { art: 'hinweis'; text: string };

/** Wie der Antrag endete, wenn er nicht mehr offen ist. */
const ENDE: Partial<Record<TaskStatus, string>> = {
    [TaskStatus.Approved]: 'Die Schulleitung hat den Antrag genehmigt.',
    [TaskStatus.Rejected]: 'Die Schulleitung hat den Antrag abgelehnt.',
    [TaskStatus.Withdrawn]: 'Die Lehrkraft hat den Antrag zurückgezogen.',
};

function ihreAntwort(b: Beteiligung): string {
    if (b.status === 'Approved') return b.kommentar ? `Sie haben zugestimmt: „${b.kommentar}“` : 'Sie haben zugestimmt.';
    return `Sie haben einen Einwand erhoben: „${b.kommentar ?? ''}“`;
}

export function freigabeLage(b: Beteiligung, antrag: Pick<Task, 'status' | 'darf'>): Lage {
    const beantwortet = b.status === 'Approved' || b.status === 'Rejected';
    if (antrag.darf?.includes('antworten')) {
        return beantwortet ? { art: 'beantwortet', text: ihreAntwort(b) } : { art: 'antworten' };
    }
    const ende = ENDE[antrag.status];
    if (!ende) return { art: 'hinweis', text: 'Sie bekommen diesen Antrag zur Kenntnis. Eine Antwort ist nicht nötig.' };
    const eigene = beantwortet ? ihreAntwort(b) : b.status === 'PendingApproval' ? 'Ihre Antwort ist nicht mehr nötig.' : '';
    return { art: 'hinweis', text: [ende, eigene].filter(Boolean).join(' ') };
}
