/**
 * offeneStunden.ts – was in der Matrix noch zu verteilen ist (docs/ERLEDIGT.md, Schritt 5).
 *
 * Wie viele Stunden ein Fach in einer Klasse hat, sagt der Server (Paket stunden); hier wird nur
 * summiert, damit die Zahlen beim Zuteilen sofort mitgehen. Offen ist eine Zelle ohne Zuteilung,
 * zwei Lehrkräfte in derselben Zelle zählen einmal (wie Tafel.Bilanz im Backend).
 */
import type { Class, Subject } from "#lib/models/api.gen.ts";
import { stundenText } from "./stundenText";

type StundenIn = (classId: number, subjectId: string) => number;

/** Eine Zelle der Matrix, die Stunden hat. */
export interface Stundenzelle {
    klasse: Class;
    fach: Subject;
    stunden: number;
    offen: boolean;
}

export interface Summe {
    gesamt: number;
    offen: number;
}

export function stundenzellen(klassen: Class[], faecher: Subject[], stundenIn: StundenIn, vergeben: (classId: number, subjectId: string) => boolean): Stundenzelle[] {
    return klassen.flatMap((klasse) =>
        faecher
            .map((fach) => ({ klasse, fach, stunden: stundenIn(klasse.id, fach.id), offen: !vergeben(klasse.id, fach.id) }))
            .filter((zelle) => zelle.stunden > 0)
    );
}

/** Summen nach einem Schlüssel, etwa je Klasse oder je Fach und Jahrgang. */
export function summen(zellen: Stundenzelle[], schluessel: (z: Stundenzelle) => string | number): Record<string, Summe> {
    const je: Record<string, Summe> = {};
    for (const zelle of zellen) {
        const summe = (je[schluessel(zelle)] ??= { gesamt: 0, offen: 0 });
        summe.gesamt += zelle.stunden;
        if (zelle.offen) summe.offen += zelle.stunden;
    }
    return je;
}

export function offenText(summe: Summe | undefined): string {
    if (!summe) return "ohne Stunden";
    return summe.offen === 0 ? "alles verteilt" : `${stundenText(summe.offen)} Std. offen`;
}

/**
 * Die Fächer, die in diesen Klassen Stunden haben, und die Klassen, die eines davon haben: Zeilen und
 * Spalten ohne eine einzige Zelle fehlen. Ohne Stunden bleibt eine Zelle nur, wenn schon ein Wunsch
 * oder eine Zuteilung darin steht: Sonst wäre der Eintrag unsichtbar.
 */
export function mitStunden(klassen: Class[], faecher: Subject[], stundenIn: StundenIn, eintraege: { class_id: number; subject_id: string }[]): { klassen: Class[]; faecher: Subject[] } {
    const belegt = new Set(eintraege.map((e) => `${e.class_id}-${e.subject_id}`));
    const gibtEs = (k: Class, f: Subject) => stundenIn(k.id, f.id) > 0 || belegt.has(`${k.id}-${f.id}`);
    const zeilen = faecher.filter((f) => klassen.some((k) => gibtEs(k, f)));
    return { klassen: klassen.filter((k) => zeilen.some((f) => gibtEs(k, f))), faecher: zeilen };
}
