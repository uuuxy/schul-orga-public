/** lehrkraefte.ts – Reihenfolge und Auslastung in der Liste der Lehrkräfte im Cockpit. */
import type { Wish } from "#lib/models/api.gen.ts";
import type { LehrkraftImCockpit } from "#lib/state/matrixState.svelte.ts";
import { passtZu } from "#lib/utils/lehrkraft.ts";
import { istPrioritaet, type Prioritaet } from "./prioritaet";

export interface Zelle {
    classId: number;
    subjectId: string;
}

export type LehrkraftZeile = LehrkraftImCockpit & { stufe: Prioritaet | null };

/** Wer sich die Zelle wünscht, zuerst, nach der Stufe; die übrigen nach dem Kürzel. */
export function lehrkraefteFuer(alle: LehrkraftImCockpit[], wuensche: Wish[], zelle: Zelle | null, suche: string): LehrkraftZeile[] {
    const stufen: Record<string, Prioritaet> = {};
    for (const w of wuensche) {
        if (zelle && w.class_id === zelle.classId && w.subject_id === zelle.subjectId && istPrioritaet(w.priority)) stufen[w.user_kuerzel] = w.priority;
    }
    return alle
        .filter((l) => passtZu(l, suche))
        .map((l) => ({ ...l, stufe: stufen[l.kuerzel] ?? null }))
        .sort((a, b) => (a.stufe ?? 9) - (b.stufe ?? 9) || a.kuerzel.localeCompare(b.kuerzel, "de"));
}

/** Über dem Soll: Fehler. Genau erreicht: Erfolg. Ohne Soll (kein Deputat) und sonst: neutral. */
export function auslastungKlasse(zugeteilt: number, soll: number | null): string {
    if (soll !== null && zugeteilt > soll) return "bg-error-container text-on-error-container";
    if (soll !== null && soll > 0 && zugeteilt === soll) return "bg-success-container text-on-success-container";
    return "bg-surface-container-highest text-on-surface-variant";
}
