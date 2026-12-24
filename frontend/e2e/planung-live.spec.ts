// Die Matrix aktualisiert sich bei allen sofort (Entscheidung vom 09.11.2026). Genau dieser Test
// hätte gezeigt, dass die Live-Verbindung nie funktioniert hat: Drei Middleware-Hüllen reichten
// Hijack nicht durch, jeder WebSocket-Aufbau scheiterte.
import { expect, test } from '@playwright/test';
import { abfrageLaeuft, fachHinzufuegen, kollegium, person } from './hilfen';

const ZELLE = 'Deutsch, 5f1';

test('Ein Wunsch erscheint bei der Kollegin sofort, ohne Neuladen', async ({ browser }) => {
    await kollegium(browser, 'mueller', 'schmidt');
    await abfrageLaeuft(await person(browser, 'admin'));

    const mueller = await person(browser, 'mueller');
    const schmidt = await person(browser, 'schmidt');
    await fachHinzufuegen(mueller, 'Deutsch', ZELLE);
    await fachHinzufuegen(schmidt, 'Deutsch', ZELLE);

    await mueller.getByRole('cell', { name: ZELLE, exact: true }).click();
    await mueller.getByRole('menuitemradio', { name: /Sehr gern/ }).click();

    await expect(schmidt.getByRole('cell', { name: ZELLE, exact: true }).getByRole('listitem', { name: 'MUE, Wunsch Sehr gern' }))
        .toBeVisible({ timeout: 5_000 });
});
