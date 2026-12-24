/** monat.ts – das Raster des Monatskalenders: ganze Wochen von Montag bis Sonntag. */
import { todayISO } from "#lib/utils/taskDate.ts";

export interface Tag {
    /** „2026-12-24“ */
    iso: string;
    tag: number;
    /** Falsch bei den Tagen davor und danach, die die erste und letzte Woche füllen. */
    imMonat: boolean;
    heute: boolean;
}

export const WOCHENTAGE = ["Mo", "Di", "Mi", "Do", "Fr", "Sa", "So"];

const utc = (monat: string, tag = 1) => new Date(Date.UTC(Number(monat.slice(0, 4)), Number(monat.slice(5, 7)) - 1, tag));

/** „2026-12“ aus der Adresse; ohne gültige Angabe der laufende Monat. */
export const monatAus = (text: string | null, heute = todayISO()): string =>
    text && /^\d{4}-(0[1-9]|1[0-2])$/.test(text) ? text : heute.slice(0, 7);

export function verschoben(monat: string, um: number): string {
    const d = utc(monat);
    d.setUTCMonth(d.getUTCMonth() + um);
    return d.toISOString().slice(0, 7);
}

/** „Dezember 2026“ */
export const monatsname = (monat: string): string =>
    utc(monat).toLocaleDateString("de-DE", { month: "long", year: "numeric", timeZone: "UTC" });

/** „Donnerstag, 24. Dezember 2026“ */
export const tagesname = (iso: string): string =>
    utc(iso, Number(iso.slice(8))).toLocaleDateString("de-DE", { weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "UTC" });

/** Die Wochen, in denen der Monat liegt, je sieben Tage. */
export function wochen(monat: string, heute = todayISO()): Tag[][] {
    const vorlauf = (utc(monat).getUTCDay() + 6) % 7;
    const laenge = utc(verschoben(monat, 1), 0).getUTCDate();
    return Array.from({ length: Math.ceil((vorlauf + laenge) / 7) }, (_, woche) =>
        Array.from({ length: 7 }, (_, i) => {
            const d = utc(monat, woche * 7 + i - vorlauf + 1);
            const iso = d.toISOString().slice(0, 10);
            return { iso, tag: d.getUTCDate(), imMonat: iso.startsWith(monat), heute: iso === heute };
        }),
    );
}
