/**
 * zweige.ts – die Zweige der Schule: ihr Buchstabe (wie in Klassennamen) und ihr Name. Die Oberstufe
 * zählt im Filter dazu; ihre Spalten in der Matrix sind Kurse, keine Klassen.
 */
import type { Class } from "#lib/models/api.gen.ts";

export const branchDisplayNames: Record<string, string> = {
    "F": "Förderstufe",
    "G": "Gymnasialzweig",
    "R": "Realschulzweig",
    "H": "Hauptschulzweig",
    "O": "Oberstufe"
};

export function getBranchId(raw: string): string {
    const trimmed = (raw || "").trim();
    const val = trimmed.toLowerCase();
    if (val === "f" || val === "foe" || val.includes("förder") || val.includes("forder")) return "F";
    if (val === "g" || val.includes("gym")) return "G";
    if (val === "r" || val.includes("real")) return "R";
    if (val === "h" || val.includes("haupt")) return "H";
    if (val === "o" || val.includes("oberstufe")) return "O";
    return trimmed;
}

export const istOberstufe = (klasse: Pick<Class, "school_type">) => getBranchId(klasse.school_type) === "O";

const PHASEN: Record<number, string> = { 11: "E-Phase", 12: "Q1/Q2", 13: "Q3/Q4" };

/** „Jahrgang 5“, in der Oberstufe „Jahrgang 12 (Q1/Q2)“ */
export const jahrgangName = (jahrgang: number) => `Jahrgang ${jahrgang}${PHASEN[jahrgang] ? ` (${PHASEN[jahrgang]})` : ""}`;
