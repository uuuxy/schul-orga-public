/** vorgaben.ts – womit die Dialoge der Abfrage anfangen: Mailtexte und Fristen. */
import { todayISO } from "#lib/utils/taskDate.ts";

/** [Frist] ersetzt der Server durch das Datum (planung_abfrage.go). */
export const einladung = (jahr: string) => `Liebe Kolleginnen und Kollegen,

die Planung für das Schuljahr ${jahr} beginnt. Bitte tragen Sie bis zum [Frist] Ihre Einsatzwünsche ein. Bis dahin können Sie alles noch ändern.

Herzliche Grüße
Ihre Schulleitung`;

export const erinnerung = (jahr: string) => `Liebe Kolleginnen und Kollegen,

Ihre Einsatzwünsche für das Schuljahr ${jahr} fehlen uns noch. Bitte tragen Sie sie bis zum [Frist] ein und geben Sie sie im letzten Schritt ab.

Herzliche Grüße
Ihre Schulleitung`;

/** Der Tag heute in n Tagen, für ein Datumsfeld. */
export function tagInTagen(n: number, heute = new Date()): string {
    return todayISO(new Date(heute.getFullYear(), heute.getMonth(), heute.getDate() + n));
}
