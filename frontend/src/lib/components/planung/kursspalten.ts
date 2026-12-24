/**
 * kursspalten.ts – In der Q-Phase stehen die Tutorien unter den Grundkursen, 12T3 in der Spalte
 * 12GK3. Eigene Spalten wären bis auf eine Zeile leer, und diese Zeile stünde weit rechts.
 */
import type { Class, Subject } from "#lib/models/api.gen.ts";

export interface Kursspalten {
    spalten: Class[];
    /** Die Spalte, in der diese Klasse steht: meist sie selbst. */
    spalteVon: (klasse: Class) => Class;
    /** Die Klasse, um die es in dieser Spalte bei diesem Fach geht: beim Tutorium 12T3 statt 12GK3. */
    klasseIn: (spalte: Class, fach: Subject) => Class;
}

export function kursspalten(klassen: Class[], stundenIn: (classId: number, subjectId: string) => number): Kursspalten {
    const jeName = new Map(klassen.map((k) => [k.name, k]));
    const spalteVon = (k: Class) => jeName.get(k.name.replace(/^(\d+)T(\d+)$/, "$1GK$2")) ?? k;
    const tutorien = new Map(klassen.filter((k) => spalteVon(k) !== k).map((k) => [spalteVon(k).id, k]));
    return {
        spalten: klassen.filter((k) => spalteVon(k) === k),
        spalteVon,
        klasseIn(spalte, fach) {
            const tutorium = tutorien.get(spalte.id);
            return tutorium && stundenIn(tutorium.id, fach.id) > 0 ? tutorium : spalte;
        }
    };
}
