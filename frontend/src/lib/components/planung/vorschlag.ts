/**
 * vorschlag.ts – die Listen des automatischen Vorschlags, je Fach eine Zeile mit den Klassen, die
 * der Filter des Cockpits gerade zeigt. Gerechnet wird der Vorschlag im Server (stunden/vorschlag.go).
 */
import type { Class, OffeneZelle, Subject, Zuteilung } from "#lib/models/api.gen.ts";

export type Vorschlagsansicht = "matrix" | "zuteilungen" | "offen";

/** „5f1: KLE, MUE · 7g1: WEB“, wo es niemand will, nur die Klassen. */
export function jeFach(zellen: OffeneZelle[], klassen: Class[], faecher: Subject[]): { fach: Subject; text: string }[] {
    return faecher
        .map((fach) => {
            const texte = klassen.flatMap((klasse) => {
                const zelle = zellen.find((z) => z.class_id === klasse.id && z.subject_id === fach.id);
                if (!zelle) return [];
                return zelle.kuerzel.length ? `${klasse.name}: ${zelle.kuerzel.join(", ")}` : klasse.name;
            });
            return { fach, text: texte.join(" · ") };
        })
        .filter((zeile) => zeile.text)
        .sort((a, b) => a.fach.name.localeCompare(b.fach.name, "de"));
}

export const alsZellen = (zuteilungen: Zuteilung[]): OffeneZelle[] =>
    zuteilungen.map((z) => ({ class_id: z.class_id, subject_id: z.subject_id, kuerzel: [z.user_kuerzel] }));
