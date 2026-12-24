// Der Assistent „Meine Einsatzwünsche“ (docs/ERLEDIGT.md, Schritt 4): Stunden angeben, einen
// Wunsch eintragen, ein Hinweis nur für die Schulleitung, absenden. Das Soll rechnet der Server;
// die Lehrkräfte-Leiste im Cockpit zeigt dasselbe Soll.
import { expect, test } from '@playwright/test';
import { abfrageLaeuft, fachHinzufuegen, kollegium, person } from './hilfen';

const ZELLE = 'Deutsch, 5f1';

test('Lehrkraft gibt Stunden, Wunsch und Hinweis ab, die Schulleitung sieht ihr Soll', async ({ browser }) => {
    const schulleitung = await person(browser, 'admin');
    await abfrageLaeuft(schulleitung);
    await kollegium(browser, 'zimmer');
    const lehrkraft = await person(browser, 'zimmer');

    await lehrkraft.goto('/meine-wuensche');
    await lehrkraft.getByLabel('Deputat (Stunden)').fill('25,5'); // deutsch, mit Komma
    await lehrkraft.getByLabel('Reduzierung (Stunden)').fill('zwei');
    await lehrkraft.getByLabel('Grund der Reduzierung').focus();
    await expect(lehrkraft.getByText('Bitte eine Zahl, etwa 2 oder 1,5.')).toBeVisible(); // Fehler am Feld
    await lehrkraft.getByLabel('Reduzierung (Stunden)').fill('2');
    await lehrkraft.getByLabel('Grund der Reduzierung').fill('Personalrat');
    await lehrkraft.getByLabel('Grund der Reduzierung').blur();
    await expect(lehrkraft.getByText(/Ihr Soll:/)).toContainText('23,5 Std.');

    await fachHinzufuegen(lehrkraft, 'Deutsch', ZELLE);
    await lehrkraft.getByRole('cell', { name: ZELLE, exact: true }).click();
    await lehrkraft.getByRole('menuitemradio', { name: /Sehr gern/ }).click();
    await expect(lehrkraft.getByText(/Sehr gern: 5 Std\./)).toBeVisible();

    await lehrkraft.getByRole('link', { name: /Sonstiges/ }).click();
    const hinweis = lehrkraft.getByLabel('Hinweis an die Schulleitung');
    await hinweis.fill('bitte nicht die 7b');
    await Promise.all([
        lehrkraft.waitForResponse((r) => r.url().includes('/planung/meine/sonstiges') && r.ok()),
        hinweis.blur()
    ]);
    await lehrkraft.reload();
    await expect(lehrkraft.getByLabel('Hinweis an die Schulleitung')).toHaveValue('bitte nicht die 7b');

    await lehrkraft.getByRole('link', { name: /Absenden/ }).click();
    await lehrkraft.getByRole('button', { name: 'Absenden' }).click();
    await expect(lehrkraft.getByRole('status').filter({ hasText: 'Abgegeben am' })).toBeVisible();

    await schulleitung.getByRole('link', { name: 'Cockpit öffnen' }).click();
    await expect(schulleitung.getByRole('listitem', { name: 'ZIM, 0 von 23,5 Stunden zugeteilt' })).toBeVisible();
});
