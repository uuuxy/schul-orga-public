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

test('Lässt sich der Mailserver der Schule Zeit, steht das da, und danach geht es weiter', async ({ page }) => {
    let weiter = () => {};
    await page.route('**/api/auth/imap-login', async (anfrage) => {
        await new Promise<void>((los) => (weiter = los));
        await anfrage.continue();
    });
    await page.goto('/login');
    await page.getByRole('textbox', { name: 'Schul-E-Mail-Adresse' }).fill('mueller');
    await page.getByLabel('E-Mail-Passwort').fill('e2e');
    await page.keyboard.press('Enter');
    await expect(page.getByRole('status').filter({ hasText: 'lässt sich gerade Zeit' })).toBeVisible();
    weiter();
    await page.waitForURL((url) => url.pathname === '/');
});

test('Antwortet der Server beim Öffnen nicht, steht das da statt der Anmeldung, und danach geht es weiter', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    let ausgefallen = true;
    await lehrkraft.route('**/api/auth/check', (anfrage) => (ausgefallen ? anfrage.fulfill({ status: 503, json: { error: 'nicht bereit' } }) : anfrage.continue()));
    const erneut = lehrkraft.getByRole('button', { name: 'Erneut versuchen' });
    for (const pfad of ['/meine-antraege', '/login']) {
        ausgefallen = true;
        await lehrkraft.goto(pfad);
        await expect(lehrkraft.getByRole('alert')).toContainText('Der Server antwortet gerade nicht.');
        await expect(lehrkraft.getByLabel('E-Mail-Passwort')).toHaveCount(0);
        await erneut.click();
        await expect(erneut).toBeVisible();
        await expect(lehrkraft).toHaveURL((url) => url.pathname === pfad);
        ausgefallen = false;
        await erneut.click();
        await expect(lehrkraft.getByRole('button', { name: 'Konto von mueller@schule.test' })).toBeVisible();
    }
});

test('Meldet sich am selben Rechner die nächste Person an, ist nichts mehr geladen, was die vorige sah', async ({ browser }) => {
    const rechner = await person(browser, 'admin');
    await rechner.evaluate(() => Object.assign(window, { vonDerVorigen: true }));
    await rechner.getByRole('button', { name: 'Konto von admin@schule.test' }).click();
    await rechner.getByRole('menuitem', { name: 'Abmelden' }).click();
    await rechner.getByRole('textbox', { name: 'Schul-E-Mail-Adresse' }).fill('mueller');
    await rechner.getByLabel('E-Mail-Passwort').fill('e2e');
    await rechner.keyboard.press('Enter');
    await expect(rechner.getByRole('button', { name: 'Konto von mueller@schule.test' })).toBeVisible();
    await expect(rechner).toHaveURL((url) => url.pathname === '/');
    expect(await rechner.evaluate(() => 'vonDerVorigen' in window)).toBe(false);
});
