/**
 * zellenEintraege.ts – Was in einer Zelle der Matrix steht.
 *
 * Je Lehrkraft ein Eintrag: zugeteilt (gefüllt) oder nur gewünscht (umrandet). Wer zugeteilt
 * ist und es sich auch gewünscht hat, steht einmal da, gefüllt und mit der Stufe des Wunsches.
 */
import type { Wish, Zuteilung } from "#lib/models/api.gen.ts";

export type ZellenEintrag = {
    kuerzel: string;
    prio: number | null;
    wunsch: Wish | null;
    zuteilung: Zuteilung | null;
};

const nachKuerzel = (a: ZellenEintrag, b: ZellenEintrag) => a.kuerzel.localeCompare(b.kuerzel, "de");

/** Zuerst die Zuteilungen, dann die übrigen Wünsche nach Stufe. */
export function zellenEintraege(wuensche: Wish[], zuteilungen: Zuteilung[]): ZellenEintrag[] {
    const wunschVon = new Map<string, Wish>();
    for (const w of wuensche) {
        if (w?.user_kuerzel) wunschVon.set(w.user_kuerzel, w);
    }

    const zugeteilt: ZellenEintrag[] = zuteilungen.map((z) => {
        const wunsch = wunschVon.get(z.user_kuerzel) ?? null;
        wunschVon.delete(z.user_kuerzel);
        return { kuerzel: z.user_kuerzel, prio: wunsch?.priority ?? null, wunsch, zuteilung: z };
    });
    const gewuenscht: ZellenEintrag[] = [...wunschVon.values()].map((w) => ({
        kuerzel: w.user_kuerzel ?? "",
        prio: w.priority,
        wunsch: w,
        zuteilung: null
    }));

    return [
        ...zugeteilt.sort(nachKuerzel),
        ...gewuenscht.sort((a, b) => (a.prio ?? 9) - (b.prio ?? 9) || nachKuerzel(a, b))
    ];
}

/**
 * Hintergrund der Zelle, solange niemand zugeteilt ist. Ein klarer Kandidat ist, wer es sich als Einziger
 * am stärksten wünscht. Wünschen es sich mehrere gleich stark, ist es ein Konflikt, und die Schulleitung
 * entscheidet. So rechnet auch der Vorschlag (stunden/vorschlag.go), nur kennt er dazu die Stunden: Ist er
 * offen, gilt sein Urteil.
 */
export function zellenTon(eintraege: ZellenEintrag[], konfliktImVorschlag?: boolean): "leer" | "kandidat" | "konflikt" | "entschieden" {
    if (eintraege.some((e) => e.zuteilung)) return "entschieden";
    if (eintraege.length === 0) return "leer";
    if (konfliktImVorschlag !== undefined) return konfliktImVorschlag ? "konflikt" : "leer";
    return eintraege.length > 1 && eintraege[0].prio === eintraege[1].prio ? "konflikt" : "kandidat";
}
