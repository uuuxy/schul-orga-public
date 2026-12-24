// Gate: Jedes Symbol erscheint als ein Zeichen aus der eigenen Schrift (ui/Icon, styles/icons.css),
// und keine Seite fragt einen fremden Server an. Vorher lud @iconify/svelte jedes Symbol beim
// Seitenaufruf von api.iconify.design: Am Handy fehlten in frischen Fenstern zunächst die Symbole,
// und jede Seite verriet dort die Adresse der Nutzer (docs/ERLEDIGT.md, Schritt 9).
//
// Fehlt die Schrift oder ihr ein Name, steht nach der Sperrfrist von font-display: block das Wort
// („inbox“) in der Fläche von 1 em und läuft über sie hinaus; das misst scrollWidth.
import { expect, test, type Page } from '@playwright/test';
import { person } from './hilfen';

async function symbolePruefen(seite: Page, pfad: string, fremd: string[]): Promise<number> {
    await seite.goto(pfad);
    await seite.waitForLoadState('networkidle');
    const { geladen, anzahl, kaputt } = await seite.evaluate(async () => {
        await document.fonts.ready;
        const symbole = [...document.querySelectorAll<HTMLElement>('.icon')].filter((s) => s.offsetParent !== null);
        return {
            geladen: document.fonts.check('24px "Material Symbols Outlined"'),
            anzahl: symbole.length,
            kaputt: symbole.filter((s) => s.scrollWidth > s.clientWidth + 1).map((s) => s.dataset.icon ?? '?'),
        };
    });
    expect(geladen, `${pfad}: Symbolschrift nicht geladen`).toBe(true);
    expect(kaputt, `${pfad}: Symbole ohne Zeichen in der Schrift`).toEqual([]);
    expect(fremd, `${pfad}: Anfragen an fremde Server`).toEqual([]);
    return anzahl;
}

test('Symbole kommen aus der eigenen Schrift, ohne fremden Server', async ({ browser }) => {
    test.setTimeout(90_000);
    let gesehen = 0;
    for (const [name, pfade] of [
        ['admin', ['/dashboard', '/dashboard/kalender', '/dashboard/einstellungen', '/dashboard/planung']],
        ['mueller', ['/', '/meine-antraege', '/mein-zweig']],
    ] as const) {
        const seite = await person(browser, name);
        const fremd: string[] = [];
        const eigen = new URL(seite.url()).host;
        seite.on('request', (r) => {
            const url = new URL(r.url());
            if (url.protocol.startsWith('http') && url.host !== eigen) fremd.push(url.host);
        });
        for (const pfad of pfade) gesehen += await symbolePruefen(seite, pfad, fremd);
    }
    expect(gesehen, 'Die Seiten zeigen Symbole').toBeGreaterThan(20);
});
