import { istOffen } from "#lib/types/domain.ts";
/**
 * urgency.ts – Wie dringend ist ein noch nicht entschiedener Antrag?
 *
 * Grundsatz: Rot nur, wenn wirklich morgen oder heute etwas passiert. Früher war
 * alles ab drei Tagen und alles Vergangene „kritisch" – wenn alles schreit, hört
 * man nichts mehr. Ein verstrichener Termin ist nicht dringend, sondern verpasst:
 * Er bekommt eine eigene, ruhige Stufe. Keine Emojis, „Termin" statt „Event".
 */
import type { Task } from '#lib/models/task.ts';
import { daysUntil, getTaskDateISO } from './taskDate';

export type UrgencyLevel = 'past' | 'critical' | 'warning' | 'info' | 'normal';

export interface UrgencyInfo {
    level: UrgencyLevel;
    daysUntil: number | null;
    message: string;
}

/** Farbrollen je Stufe – eine Stelle für Karten, Listen und den Eingang. */
export const URGENCY_CLASSES: Record<UrgencyLevel, string> = {
    past: 'bg-surface-container-highest text-on-surface-variant',
    critical: 'bg-error-container text-on-error-container',
    warning: 'bg-warning-container text-on-warning-container',
    info: 'bg-secondary-container text-on-secondary-container',
    normal: '',
};

const NORMAL: UrgencyInfo = { level: 'normal', daysUntil: null, message: '' };

/**
 * Dringlichkeit eines Antrags nach seinem Termin. Nur für Unentschiedenes
 * (Zur Entscheidung / In Abstimmung); alles andere ist „normal".
 */
export function calculateUrgency(task: Task): UrgencyInfo {
    if (!istOffen(task)) {
        return NORMAL;
    }
    const iso = getTaskDateISO(task);
    if (!iso) return NORMAL;

    const tage = daysUntil(iso);
    if (tage < 0) {
        const message = tage === -1 ? 'Termin war gestern' : `Termin war vor ${-tage} Tagen`;
        return { level: 'past', daysUntil: tage, message };
    }
    if (tage === 0) return { level: 'critical', daysUntil: 0, message: 'Termin heute' };
    if (tage === 1) return { level: 'critical', daysUntil: 1, message: 'Termin morgen' };
    if (tage <= 3) return { level: 'warning', daysUntil: tage, message: `In ${tage} Tagen` };
    if (tage <= 7) return { level: 'info', daysUntil: tage, message: `In ${tage} Tagen` };
    return NORMAL;
}

/** Kurzform für enge Listen: „vorbei", „heute", „morgen", „in 5 T.". */
export function getUrgencyTag(task: Task): string {
    const { level, daysUntil: tage } = calculateUrgency(task);
    if (level === 'normal' || tage === null) return '';
    if (tage < 0) return 'vorbei';
    if (tage === 0) return 'heute';
    if (tage === 1) return 'morgen';
    return `in ${tage} T.`;
}
