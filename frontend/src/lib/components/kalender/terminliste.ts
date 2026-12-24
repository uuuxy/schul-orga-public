/** terminliste.ts – was die Terminlisten zeigen: Auswahl der Zweige, Monate, Zeilen. */
import type { Termin } from "#lib/api/termine.ts";
import { klassenText } from "#lib/utils/klassen.ts";
import { TaskStatus } from "#lib/types/domain.ts";
import { todayISO } from "#lib/utils/taskDate.ts";
import { monatsname } from "./monat";

/** „2027-01-15“ */
export const terminTag = (t: Termin): string => t.due_date.slice(0, 10);

/** Was heute oder später stattfindet. */
export const abHeute = (termine: Termin[], heute = todayISO()): Termin[] => termine.filter((t) => terminTag(t) >= heute);

/** Die Termine der gewählten Zweige und der ganzen Schule; ohne Wahl alle. */
export const inZweigen = (termine: Termin[], gewaehlt: string[]): Termin[] =>
    termine.filter((t) => gewaehlt.length === 0 || !t.class || t.zweige.some((z) => gewaehlt.includes(z)));

/** Nach Monaten, in der Reihenfolge der Termine: „Januar 2027“ und seine Termine. */
export function nachMonat(termine: Termin[]): { monat: string; termine: Termin[] }[] {
    const monate: { monat: string; termine: Termin[] }[] = [];
    for (const termin of termine) {
        const monat = monatsname(terminTag(termin));
        if (monate.at(-1)?.monat !== monat) monate.push({ monat, termine: [] });
        monate.at(-1)!.termine.push(termin);
    }
    return monate;
}

export const istOffen = (t: Termin): boolean => t.status !== TaskStatus.Approved;

/** „7G1, 7G2 · Tagesexkursion · MUE, Begleitung: WEB · noch nicht entschieden“ */
export function terminText(t: Termin): string {
    const wer = [t.teacher_code, t.begleitung.trim() && `Begleitung: ${t.begleitung.trim()}`].filter(Boolean).join(", ");
    return [klassenText(t.class) || "ganze Schule", t.category, wer, istOffen(t) && "noch nicht entschieden"].filter(Boolean).join(" · ");
}

/** Der Antrag dahinter, für die Schulleitung. */
export const antragsLink = (t: Termin): string => `/dashboard?reiter=alle&antrag=${t.id}`;
