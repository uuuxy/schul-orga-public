/**
 * schritte.ts – Die Schritte des Assistenten „Meine Einsatzwünsche“ und was er daraus rechnet.
 *
 * Fünf kurze Schritte statt vier: Die Stunden kommen zuerst, weil die Wunsch-Schritte an ihnen
 * messen; „Prüfen und absenden“ bleibt ein eigener Schritt (docs/OFFEN.md, Entscheidungen).
 * Der Schritt steht in der Adresse (?schritt=…), so führt die Zurück-Taste zum vorigen.
 */
import type { Wish } from "#lib/models/api.gen.ts";
import { stundenText } from "../stundenText";

export const SCHRITTE = [
    { id: "stunden", titel: "Stunden" },
    { id: "weiterfuehren", titel: "Weiterführen" },
    { id: "wuensche", titel: "Neue Wünsche" },
    { id: "sonstiges", titel: "Sonstiges" },
    { id: "absenden", titel: "Absenden" }
] as const;

export type SchrittId = (typeof SCHRITTE)[number]["id"];

/** Der Schritt aus der Adresse; Unbekanntes führt zum ersten. */
export function schrittAus(wert: string | null): SchrittId {
    return SCHRITTE.find((s) => s.id === wert)?.id ?? "stunden";
}

/** Der Schritt davor (-1) oder danach (1), null am Rand. */
export function nachbar(id: SchrittId, richtung: 1 | -1): SchrittId | null {
    const i = SCHRITTE.findIndex((s) => s.id === id) + richtung;
    return SCHRITTE[i]?.id ?? null;
}

/** Stunden der eigenen Wünsche je Stufe (Index 0 „Sehr gern“); die Stunden je Zelle kommen vom Server. */
export function stundenJeStufe(wuensche: Wish[], kuerzel: string, stundenIn: (classId: number, subjectId: string) => number): [number, number, number] {
    const summe: [number, number, number] = [0, 0, 0];
    for (const w of wuensche) {
        if (w.user_kuerzel === kuerzel && w.priority >= 1 && w.priority <= 3) summe[w.priority - 1] += stundenIn(w.class_id, w.subject_id);
    }
    return summe;
}

/** Hinweis statt Grenze: „Sehr gern“ darf über dem Soll liegen, die Lehrkraft soll es nur wissen. */
export function bilanzHinweis(soll: number | null, sehrGern: number): string {
    if (soll === null) return "Geben Sie im ersten Schritt Ihr Deputat an, dann sehen Sie hier, wie weit Ihre Wünsche reichen.";
    if (sehrGern > soll) {
        return `„Sehr gern“ ergibt ${stundenText(sehrGern)} Std., mehr als Ihr Soll von ${stundenText(soll)} Std. Das ist möglich, die Schulleitung wählt dann aus.`;
    }
    return "";
}
