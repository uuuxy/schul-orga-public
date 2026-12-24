import { expect, test, type Page } from '@playwright/test';
import { abschicken, antragsart, antragsarten, einmalig, inTagen, person } from './hilfen';

/** Was beim Abschicken schiefgehen kann: kein Netz, eine verlorene Antwort, die Seite zu früh verlassen. */

async function ausfuellen(page: Page, titel: string): Promise<void> {
    await antragsart(page, 'Sonstiges');
    await page.getByLabel('Titel').fill(titel);
    await page.getByLabel('Datum').fill(inTagen(20));
    await page.getByLabel('Klasse / Kurs').fill('5a');
    await page.getByLabel('Beschreibung').fill('Ein Projekttag in der Aula.');
}

const eingereicht = (page: Page) => page.getByRole('heading', { name: 'Antrag eingereicht' });
const wartet = (page: Page) => page.getByText('Der Antrag ist noch nicht abgeschickt');

async function genauEiner(page: Page, titel: string): Promise<void> {
    await page.goto('/meine-antraege');
    await expect(page.getByText(titel)).toHaveCount(1);
}

test('Ohne Netz bleibt der Antrag stehen und geht ab, sobald es wieder da ist', async ({ browser }) => {
    const page = await person(browser, einmalig('lk'));
    const titel = einmalig('Projekttag');
    await ausfuellen(page, titel);

    await page.context().setOffline(true);
    await abschicken(page);
    await expect(wartet(page)).toBeVisible();
    await expect(page.getByLabel('Titel')).toHaveValue(titel);

    await page.context().setOffline(false);
    await expect(eingereicht(page)).toBeVisible();
    await genauEiner(page, titel);
});

test('Geht nur die Antwort verloren, bleibt es ein Antrag, mit dem, was zuletzt im Formular stand', async ({ browser }) => {
    const page = await person(browser, einmalig('lk'));
    const titel = einmalig('Lesenacht');
    await ausfuellen(page, titel);
    await page.route('**/api/tasks', async (route) => {
        await route.fetch(); // Der Server hat ihn, das Formular erfährt es nicht.
        await route.abort();
        await page.unroute('**/api/tasks');
    });
    await abschicken(page);
    await expect(wartet(page)).toBeVisible();

    await page.getByLabel('Titel').fill(`${titel} neu`);
    await expect(wartet(page)).toBeHidden();
    await abschicken(page);
    await expect(eingereicht(page)).toBeVisible();
    await genauEiner(page, `${titel} neu`);
});

test('Wer ein angefangenes Formular verlässt, wird gefragt; ein unberührtes nicht', async ({ browser }) => {
    const page = await person(browser, einmalig('lk'));
    const frage = page.getByRole('dialog', { name: 'Antrag verwerfen?' });
    const zurueck = page.getByRole('link', { name: 'Andere Antragsart' });
    const auswahl = page.getByRole('heading', { name: 'Neuer Antrag' });

    for (const art of await antragsarten(page)) {
        await antragsart(page, art);
        await zurueck.click();
        await expect(auswahl, `${art}: unberührt, also ohne Frage`).toBeVisible();
    }

    await antragsart(page, 'Raumänderung');
    await page.getByLabel('Klasse / Kurs').fill('5a');
    await page.goBack();
    await frage.getByRole('button', { name: 'Abbrechen' }).click();
    await expect(page.getByLabel('Klasse / Kurs')).toHaveValue('5a');

    await zurueck.click();
    await frage.getByRole('button', { name: 'Verwerfen' }).click();
    await expect(auswahl).toBeVisible();
});
