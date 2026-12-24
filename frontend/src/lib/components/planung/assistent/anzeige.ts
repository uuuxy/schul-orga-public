/** anzeige.ts – Kleine Helfer für die Anzeige im Assistenten (bewusst kein .svelte.ts: reine Funktionen). */

/** Die Wahl zur Klassenleitung; die Werte speichert der Server so (domain.Sonstiges). */
export const KLASSENLEITUNG = [
    { value: "Fortsetzung", label: "Weiterführen" },
    { value: "Neu", label: "Neu übernehmen" },
    { value: "Keine", label: "Keine" }
];

export function klassenleitungText(wert: string): string {
    return KLASSENLEITUNG.find((k) => k.value === wert)?.label ?? "–";
}

/** Eine Zahl aus einem Zahlenfeld; leer oder ungültig ist null. */
export function zahl(wert: unknown): number | null {
    return typeof wert === "number" && Number.isFinite(wert) ? wert : null;
}

/** „9. November 2026 um 14:30“ */
export function zeitText(iso: string): string {
    return new Date(iso).toLocaleString("de-DE", { dateStyle: "long", timeStyle: "short" });
}

/** „30.11.2026“ */
export function datumText(iso: string): string {
    return new Date(iso).toLocaleDateString("de-DE");
}

/** Eine Stundenzahl aus einem Textfeld, mit Komma oder Punkt („25,5“). Leer ist null, Unsinn NaN. */
export function stundenAusText(text: string | null | undefined): number | null {
    const t = (text ?? "").trim().replace(",", ".");
    if (t === "") return null;
    return /^\d+(\.\d+)?$/.test(t) ? Number(t) : Number.NaN;
}

/** Für das Textfeld: „25,5“, leer ohne Wert. */
export function stundenFuerFeld(stunden: number | null): string {
    return stunden === null ? "" : stunden.toLocaleString("de-DE", { maximumFractionDigits: 1, useGrouping: false });
}

export function deputatFehler(deputat: number | null): string {
    if (deputat === null) return "";
    if (Number.isNaN(deputat)) return "Bitte eine Zahl, etwa 25,5.";
    return deputat > 40 ? "Höchstens 40 Stunden." : "";
}

export function reduzierungFehler(reduzierung: number | null, deputat: number | null): string {
    if (reduzierung === null) return "";
    if (Number.isNaN(reduzierung)) return "Bitte eine Zahl, etwa 2 oder 1,5.";
    return deputat !== null && reduzierung > deputat ? "Höchstens so viel wie Ihr Deputat." : "";
}
