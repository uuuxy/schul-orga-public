/**
 * prioritaet.ts – Die drei Stufen eines Wunsches, an einer Stelle.
 *
 * Worte statt Rangfolge: „Erstwunsch“ klang, als gäbe es nur einen, man kann aber beliebig
 * viele Wünsche mit Stufe 1 abgeben (docs/OFFEN.md, Entscheidungen). In der Matrix steht
 * die Ziffer am Kürzel, im Menü und im Tooltip das Wort.
 */
export type Prioritaet = 1 | 2 | 3;

export const PRIORITAETEN: readonly { stufe: Prioritaet; wort: string }[] = [
    { stufe: 1, wort: "Sehr gern" },
    { stufe: 2, wort: "Gern" },
    { stufe: 3, wort: "Wenn nötig" }
];

export function istPrioritaet(wert: unknown): wert is Prioritaet {
    return wert === 1 || wert === 2 || wert === 3;
}

/** Das Wort zur Stufe, „“ für alles andere. */
export function prioritaetWort(wert: unknown): string {
    return PRIORITAETEN.find((p) => p.stufe === wert)?.wort ?? "";
}

/** Die Ziffer im Chip: kräftig für Stufe 1, ruhiger für 2 und 3. Nur M3-Rollen. */
export function prioritaetKlasse(wert: unknown): string {
    if (wert === 1) return "bg-primary text-on-primary";
    if (wert === 2) return "bg-secondary-container text-on-secondary-container";
    return "bg-surface-container-highest text-on-surface-variant";
}
