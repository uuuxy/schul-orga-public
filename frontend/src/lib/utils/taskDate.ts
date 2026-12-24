/**
 * taskDate.ts – der Termin eines Antrags und Rechnen mit Kalendertagen.
 *
 * Der Termin steht nur in due_date, einem Tag ohne Uhrzeit (Migration 060); geliefert wird er als
 * `JJJJ-MM-TTT00:00:00Z`. Es zählt nur der Datumsteil: `new Date(due_date)` schöbe die Mitternacht in
 * die Ortszeit (01:00, im Sommer 02:00). Gerechnet wird deshalb in UTC-Kalendertagen.
 */

const WOCHENTAGE = ['So', 'Mo', 'Di', 'Mi', 'Do', 'Fr', 'Sa'];
const TAG_MS = 86_400_000;

/** Termin als `JJJJ-MM-TT`, sonst null. */
export function getTaskDateISO(task: { due_date?: string | null }): string | null {
    return task.due_date?.slice(0, 10) || null;
}

function utcTag(iso: string): number {
    const [j, m, t] = iso.split('-').map(Number);
    return Date.UTC(j, m - 1, t);
}

/** Ganze Kalendertage von heute (Ortszeit) bis zum Termin; negativ = vorbei. */
export function daysUntil(iso: string, heute: Date = new Date()): number {
    const basis = Date.UTC(heute.getFullYear(), heute.getMonth(), heute.getDate());
    return Math.round((utcTag(iso) - basis) / TAG_MS);
}

/** „Di" */
export function weekdayShort(iso: string): string {
    return WOCHENTAGE[new Date(utcTag(iso)).getUTCDay()];
}

/** „10.11.2026", mit `mitJahr = false` „10.11." */
export function formatDateDE(iso: string, mitJahr = true): string {
    const [j, m, t] = iso.split('-');
    return mitJahr ? `${t}.${m}.${j}` : `${t}.${m}.`;
}

/** Heute als `YYYY-MM-DD` in Ortszeit (toISOString() wäre UTC und kurz nach
 *  Mitternacht noch „gestern"). */
export function todayISO(heute: Date = new Date()): string {
    const m = String(heute.getMonth() + 1).padStart(2, '0');
    const t = String(heute.getDate()).padStart(2, '0');
    return `${heute.getFullYear()}-${m}-${t}`;
}
