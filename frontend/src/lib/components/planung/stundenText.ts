/** Stunden für die Anzeige: deutsches Komma, höchstens eine Nachkommastelle, „–“ ohne Wert. */
export function stundenText(stunden: number | null | undefined): string {
    if (stunden === null || stunden === undefined) return "–";
    return stunden.toLocaleString("de-DE", { maximumFractionDigits: 1 });
}
