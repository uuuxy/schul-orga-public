/**
 * date.ts – ein Zeitpunkt vom Server in deutscher Schreibweise und Ortszeit: „05.10.2026, 14:30“.
 * Für Tage ohne Uhrzeit, etwa den Termin eines Antrags, gibt es taskDate.ts.
 */
export function formatDate(zeitpunkt: string | null | undefined, mitUhrzeit = true): string {
    const wert = new Date(zeitpunkt || NaN);
    if (Number.isNaN(wert.getTime())) return '–';
    return wert.toLocaleString('de-DE', {
        day: '2-digit', month: '2-digit', year: 'numeric',
        ...(mitUhrzeit && { hour: '2-digit', minute: '2-digit' }),
    });
}
