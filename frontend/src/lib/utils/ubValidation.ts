/**
 * ubValidation.ts – ein Unterrichtsbesuch braucht drei Unterrichtstage Vorlauf (Montag bis Freitag),
 * gerechnet wie auf dem Server (task_validation_helpers.go, validateUBRules).
 */
import { formatDateDE, todayISO, weekdayShort } from './taskDate';

const VORLAUF_TAGE = 3;

/** Der erste Tag, an dem ein heute beantragter Besuch stattfinden kann, als JJJJ-MM-TT. */
export function fruehesterBesuch(heute: Date = new Date()): string {
    const tag = new Date(heute.getFullYear(), heute.getMonth(), heute.getDate());
    for (let unterrichtstage = 0; unterrichtstage < VORLAUF_TAGE; ) {
        tag.setDate(tag.getDate() + 1);
        if (tag.getDay() !== 0 && tag.getDay() !== 6) unterrichtstage++;
    }
    return todayISO(tag);
}

/** Die Meldung am Datumsfeld, leer, wenn der Termin passt oder noch fehlt. */
export function fristFehler(datum: string, heute: Date = new Date()): string {
    const ab = fruehesterBesuch(heute);
    return datum && datum < ab ? `Frühestens am ${weekdayShort(ab)}, ${formatDateDE(ab)}: drei Unterrichtstage Vorlauf.` : '';
}
