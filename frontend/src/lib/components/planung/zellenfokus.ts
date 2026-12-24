/**
 * zellenfokus.ts – mit den Pfeiltasten durch eine Tabelle, wie in Google Sheets: durch die Matrix
 * (MatrixTabelle, dort hält Tab nur einmal) und durch Kurse und Stunden (Zahlentabelle). Zellen
 * ohne Knopf oder Feld, etwa „nicht in der Stundentafel“, werden übersprungen.
 */
const SCHRITTE: Record<string, [zeile: number, spalte: number]> = {
    ArrowUp: [-1, 0],
    ArrowDown: [1, 0],
    ArrowLeft: [0, -1],
    ArrowRight: [0, 1]
};

/** taste: welche Taste gilt, wenn es nicht die gedrückte ist (Eingabe wie Pfeil nach unten). */
export function zellenpfeil(e: KeyboardEvent, taste = e.key): void {
    const schritt = SCHRITTE[taste];
    const zelle = (e.target as HTMLElement).closest("td");
    const zeilen = zelle?.closest("tbody")?.rows;
    if (!schritt || !zelle || !zeilen || !(e.target as HTMLElement).matches("[data-zelle]")) return;
    e.preventDefault();

    let zeile = (zelle.parentElement as HTMLTableRowElement).sectionRowIndex;
    let spalte = zelle.cellIndex;
    for (;;) {
        zeile += schritt[0];
        spalte += schritt[1];
        const ziel = zeilen[zeile]?.cells[spalte];
        if (!ziel) return;
        const knopf = ziel.querySelector<HTMLElement>("[data-zelle]");
        if (knopf) return knopf.focus();
    }
}
