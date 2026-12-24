/**
 * validation.ts – Ab Jahrgang 7 gehört zur Klasse der Zweig („9G“, „10 R“): Danach richtet sich,
 * welche Zweigleitung gefragt wird.
 */
const OHNE_ZWEIG = /^(0?(?:[7-9]|10))(?!\s*[grh])/i;

/** Liefert, was an der Eingabe fehlt, sonst null. Mehrere Klassen trennt ein Komma, „&“, „+“ oder „/“. */
export function validateClassInput(input: string | null | undefined): string | null {
    for (const klasse of (input ?? '').split(/[,&+/]/)) {
        const stufe = klasse.trim().match(OHNE_ZWEIG)?.[1];
        if (stufe) return `Für Klasse ${stufe} bitte den Zweig angeben, zum Beispiel ${stufe}G, ${stufe}R oder ${stufe}H.`;
    }
    return null;
}
