// Der Kern der Anwendung: Eine Lehrkraft stellt einen Antrag, die Schulleitung entscheidet.
import { expect, test } from '@playwright/test';
import { abschicken, antragsart, einmalig, inTagen, person, snackbar } from './hilfen';

test('Lehrkraft stellt einen Antrag, der Eingang zeigt ihn sofort, die Schulleitung genehmigt', async ({ browser }) => {
    const titel = einmalig('Projekttag');
    const schulleitung = await person(browser, 'admin');
    await expect(schulleitung.getByRole('link', { name: /Anträge/ }).first()).toBeVisible();

    const lehrkraft = await person(browser, 'mueller');
    await antragsart(lehrkraft, 'Sonstiges');
    await lehrkraft.getByLabel('Titel').fill(titel);
    await lehrkraft.locator('#class').fill('7G');
    await lehrkraft.locator('input[type=date]').fill(inTagen(30));
    await lehrkraft.locator('#description').fill('Ein Tag zum Thema Wasser, mit Gästen von außen.');
    await abschicken(lehrkraft);
    await expect(lehrkraft.getByText('Antrag eingereicht')).toBeVisible();

    // Ohne Neuladen: Der Eingang hängt an der Live-Verbindung (Server-Sent Events).
    const zeile = schulleitung.getByText(titel).first();
    await expect(zeile).toBeVisible({ timeout: 10_000 });

    await zeile.click();
    await schulleitung.getByRole('button', { name: 'Genehmigen' }).first().click();
    await schulleitung.getByRole('dialog').getByRole('button', { name: 'Genehmigen' }).click();
    await expect(snackbar(schulleitung)).toContainText(`„${titel}“ genehmigt`);

    await lehrkraft.goto('/meine-antraege');
    // Ist entschieden, steht nur noch die Entscheidung da. Wie es dazu kam, steht hinter „Verlauf“.
    const karte = lehrkraft.getByRole('listitem').filter({ hasText: titel });
    await expect(karte.getByText('Genehmigt', { exact: true })).toBeVisible();
    await expect(karte).toContainText('Schulleitung – genehmigt');
    await expect(karte.getByText('Eingereicht')).toBeHidden();
    await karte.getByText('Verlauf').click();
    await expect(karte.getByText('Eingereicht')).toBeVisible();
});

test('Das Klassenfeld sagt am Feld, was fehlt: die Klasse, den Zweig', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    await antragsart(lehrkraft, 'Sonstiges');
    // Das Feld ist Pflicht und sagt es auch: Sternchen wie bei Titel und Datum.
    await expect(lehrkraft.locator('label[for=class]')).toHaveText(/\*$/);
    await lehrkraft.getByLabel('Titel').fill(einmalig('Ohne Zweig'));
    await lehrkraft.locator('input[type=date]').fill(inTagen(30));
    await lehrkraft.locator('#description').fill('Erst ohne Zweig, dann ohne Klasse.');

    // Klassen 7 bis 10 brauchen den Zweig, sonst findet der Antrag keine Zweigleitung.
    await lehrkraft.locator('#class').fill('7a');
    await lehrkraft.locator('#class').blur();
    await expect(lehrkraft.getByText('Für Klasse 7 bitte den Zweig angeben')).toBeVisible();
    await abschicken(lehrkraft);
    await expect(lehrkraft.getByText('Antrag eingereicht')).toHaveCount(0);

    await lehrkraft.locator('#class').fill('');
    await expect(lehrkraft.locator('#class')).toHaveAccessibleDescription('Bitte ausfüllen.');
    await lehrkraft.locator('#class').fill('7G');
    await abschicken(lehrkraft);
    await expect(lehrkraft.getByText('Antrag eingereicht')).toBeVisible();
});

test('Die Schulleitung stellt selbst einen Antrag: „Neuer Antrag“ steht in ihrer Navigation, auch am Handy', async ({ browser }) => {
    for (const groesse of [undefined, { width: 390, height: 844 }]) {
        const schulleitung = await person(browser, 'admin', groesse);
        const navigation = schulleitung.getByRole('navigation', { name: 'Hauptnavigation' });
        await navigation.getByRole('link', { name: 'Neuer Antrag' }).click();
        await schulleitung.getByRole('link', { name: 'Sonstiges', exact: true }).click();
        await expect(schulleitung.getByRole('button', { name: 'Antrag abschicken' })).toBeVisible();
        // Zurück zur Wahl der Art, und über die Navigation wieder zu den Anträgen.
        await schulleitung.getByRole('link', { name: 'Andere Antragsart' }).click();
        await expect(schulleitung.getByRole('heading', { level: 1, name: 'Neuer Antrag' })).toBeVisible();
        await navigation.getByRole('link', { name: /^Anträge/ }).click();
        await expect(schulleitung).toHaveURL(/\/dashboard$/);
    }
});

test('Ein zurückgezogener Antrag lässt sich nicht mehr entscheiden oder aus dem Archiv holen', async ({ browser }) => {
    const titel = einmalig('Zurueckgezogen');
    const lehrkraft = await person(browser, 'mueller');
    await antragsart(lehrkraft, 'Sonstiges');
    await lehrkraft.getByLabel('Titel').fill(titel);
    await lehrkraft.locator('#class').fill('7G');
    await lehrkraft.locator('input[type=date]').fill(inTagen(30));
    await lehrkraft.locator('#description').fill('Wird gleich zurückgezogen.');
    await abschicken(lehrkraft);
    await expect(lehrkraft.getByText('Antrag eingereicht')).toBeVisible();

    await lehrkraft.goto('/meine-antraege');
    await lehrkraft.getByRole('listitem').filter({ hasText: titel }).getByRole('button', { name: 'Zurückziehen' }).click();
    await lehrkraft.getByRole('dialog').getByRole('button', { name: 'Zurückziehen' }).click();
    await expect(lehrkraft.getByRole('listitem').filter({ hasText: titel })).toContainText('Zurückgezogen');

    // Über die Schnittstelle: Entscheiden ist abgelehnt (409), der Antrag bleibt zurückgezogen.
    const schulleitung = await person(browser, 'admin');
    const archiv: { data: { id: number; title: string }[] } = await (await schulleitung.request.get(`/api/tasks?archiv=true&q=${titel}`)).json();
    const id = archiv.data.find((a) => a.title === titel)?.id;
    expect(id, 'zurückgezogener Antrag im Archiv').toBeTruthy();
    const csrf = (await schulleitung.context().cookies()).find((c) => c.name === 'csrf_token')?.value ?? '';
    const antwort = await schulleitung.request.patch(`/api/tasks/${id}/status`, { data: { status: 'Approved' }, headers: { 'X-CSRF-Token': csrf } });
    expect(antwort.status()).toBe(409);

    // In der Oberfläche: nur der Hinweis, kein Herausholen und kein Umentscheiden.
    await schulleitung.goto('/dashboard?reiter=alle');
    await schulleitung.getByLabel('Status').selectOption('Archiv');
    await schulleitung.getByText(titel).first().click();
    await expect(schulleitung.getByText('Von der Lehrkraft zurückgezogen.')).toBeVisible();
    await expect(schulleitung.getByRole('button', { name: 'Aus dem Archiv holen' })).toHaveCount(0);
    await expect(schulleitung.getByRole('button', { name: /Doch (genehmigen|ablehnen)/ })).toHaveCount(0);
});
