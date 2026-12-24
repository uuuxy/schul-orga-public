// Anmelden und schon angemeldet sein führen zum selben Stand: Wer man ist, sagt nur /auth/check.
// Vorher setzte die Anmeldeseite die Rolle selbst, und wer schon angemeldet war, wurde dort zur
// Lehrkraft, auch die Schulleitung.
import { expect, test } from '@playwright/test';
import { person } from './hilfen';

test('Wer angemeldet ist und /login öffnet, behält seine Rolle', async ({ browser }) => {
    const schulleitung = await person(browser, 'admin');
    await schulleitung.goto('/login');
    await schulleitung.waitForURL('**/dashboard');
    await expect(schulleitung.getByRole('navigation', { name: 'Hauptnavigation' })).toBeVisible();
});

test('Nach der Anmeldung geht es auf die Seite, die man öffnen wollte, nie auf eine fremde', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    await lehrkraft.goto('/login?redirect=%2Fmeine-antraege');
    await lehrkraft.waitForURL('**/meine-antraege');
    await lehrkraft.goto('/login?redirect=https%3A%2F%2Fexample.org%2F');
    await lehrkraft.waitForURL((url) => url.pathname === '/');
    await expect(lehrkraft.getByRole('link', { name: 'Neuer Antrag' })).toBeVisible();
    await lehrkraft.goto('/login?redirect=%2Fdiese-seite-gibt-es-nicht');
    await lehrkraft.waitForURL((url) => url.pathname === '/');
    await expect(lehrkraft.getByRole('link', { name: 'Neuer Antrag' })).toBeVisible();
});

test('Hinter dem Namen steht die Domain der Schule, auch wer die ganze Adresse eintippt, kommt hinein', async ({ page }) => {
    await page.goto('/login');
    const name = page.getByRole('textbox', { name: 'Schul-E-Mail-Adresse' });
    await name.fill('Weber@Schule.test');
    await expect(name).toHaveValue('Weber');
    await expect(page.getByText('@schule.test')).toBeVisible();
    await page.getByLabel('E-Mail-Passwort').fill('e2e');
    await page.getByRole('button', { name: 'Anmelden' }).click();
    await expect(page.getByRole('button', { name: 'Konto von weber@schule.test' })).toBeVisible();
});
