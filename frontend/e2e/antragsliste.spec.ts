// Der Reiter „Alle“ und der Kalender der Schulleitung: suchen, ordnen, mehrere Anträge auf einmal
// entscheiden, im Archiv nachschlagen.
import { expect, test, type Page } from '@playwright/test';
import { apiPost, einmalig, handy, inTagen, person, snackbar, vieleAntraege } from './hilfen';

/** Stellt einen Antrag der Art „Sonstiges“ über die Schnittstelle und liefert seine Nummer. */
async function antrag(lehrkraft: Page, titel: string, tage: number): Promise<number> {
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Für die Liste', category: 'Sonstiges', class: '7G',
        due_date: `${inTagen(tage)}T00:00:00Z`,
    });
    return id;
}

test('„Reihenfolge“ ordnet die Liste, die Suche engt sie ein', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const wort = einmalig('Ordnung');
    await antrag(lehrkraft, `${wort} früh`, 700);
    await antrag(lehrkraft, `${wort} spät`, 701);

    const schulleitung = await person(browser, 'admin');
    await schulleitung.goto('/dashboard?reiter=alle');
    await schulleitung.getByRole('searchbox', { name: 'Anträge durchsuchen' }).fill(wort);
    const zeilen = schulleitung.getByRole('button', { name: new RegExp(`^${wort}`) });
    await expect(zeilen).toHaveText([`${wort} früh`, `${wort} spät`]);
    await expect(schulleitung.getByRole('main').getByText('2 Anträge', { exact: true })).toBeVisible();
    await schulleitung.getByLabel('Reihenfolge').selectOption({ label: 'Spätester Termin zuerst' });
    await expect(zeilen).toHaveText([`${wort} spät`, `${wort} früh`]);

    await schulleitung.getByLabel('Zeitraum').selectOption({ label: 'Diese Woche' });
    await expect(schulleitung.getByText('Keine Anträge gefunden')).toBeVisible();
    await schulleitung.getByRole('button', { name: 'Filter zurücksetzen' }).click();
    await expect(schulleitung.getByRole('searchbox', { name: 'Anträge durchsuchen' })).toHaveValue('');
});

test('„Weitere anzeigen“ führt bis zum letzten Antrag', async ({ browser }) => {
    const wort = einmalig('Menge');
    vieleAntraege(wort, 120);
    const schulleitung = await person(browser, 'admin');
    await schulleitung.goto('/dashboard?reiter=alle');
    await schulleitung.getByRole('searchbox', { name: 'Anträge durchsuchen' }).fill(wort);
    const seite = schulleitung.getByRole('main');
    const zeilen = schulleitung.getByRole('button', { name: new RegExp(`^${wort}`) });
    for (const [stand, anzahl] of [['50 von 120', 50], ['100 von 120', 100]] as const) {
        await expect(seite).toContainText(stand);
        await expect(zeilen).toHaveCount(anzahl);
        await seite.getByRole('button', { name: 'Weitere anzeigen' }).click();
    }
    await expect(zeilen).toHaveCount(120);
    await expect(seite.getByText('120 Anträge', { exact: true })).toBeVisible();
    await expect(seite.getByRole('button', { name: 'Weitere anzeigen' })).toHaveCount(0);
});

test('Ein Link auf einen Antrag, den es nicht mehr gibt, sagt es und führt zur Liste', async ({ browser }) => {
    const schulleitung = await person(browser, 'admin');
    for (const adresse of ['/dashboard?antrag=999999', '/dashboard?reiter=alle&antrag=999999']) {
        await schulleitung.goto(adresse);
        await expect(schulleitung.getByText('Diesen Antrag gibt es nicht mehr')).toBeVisible();
        await schulleitung.getByRole('link', { name: 'Zur Liste' }).click();
        await expect(schulleitung.getByText('Diesen Antrag gibt es nicht mehr')).toHaveCount(0);
    }
});

test('Mehrere Anträge auf einmal genehmigen, archivieren und im Archiv wiederfinden', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const wort = einmalig('Sammlung');
    await antrag(lehrkraft, `${wort} eins`, 40);
    await antrag(lehrkraft, `${wort} zwei`, 41);

    const schulleitung = await person(browser, 'admin');
    await schulleitung.goto('/dashboard?reiter=alle');
    await schulleitung.getByRole('searchbox', { name: 'Anträge durchsuchen' }).fill(wort);
    await expect(schulleitung.getByRole('main').getByText('2 Anträge', { exact: true })).toBeVisible();
    const alleAnkreuzen = schulleitung.getByRole('checkbox', { name: 'Alle sichtbaren Anträge auswählen' });
    await alleAnkreuzen.check();
    const leiste = schulleitung.getByRole('toolbar', { name: 'Ausgewählte Anträge' });
    await expect(leiste).toContainText('2 ausgewählt');
    await expect(leiste.getByRole('button', { name: 'Archivieren' })).toBeDisabled();

    await leiste.getByRole('button', { name: 'Genehmigen' }).click();
    const dialog = schulleitung.getByRole('dialog', { name: '2 Anträge genehmigen?' });
    await dialog.getByLabel('Begründung (freiwillig)').fill('Passt gut in die Projektwoche.');
    await dialog.getByRole('button', { name: 'Genehmigen' }).click();
    await expect(snackbar(schulleitung)).toContainText('2 Anträge genehmigt');

    await alleAnkreuzen.check();
    await leiste.getByRole('button', { name: 'Archivieren' }).click();
    await expect(snackbar(schulleitung)).toContainText('2 Anträge archiviert');
    await schulleitung.getByRole('button', { name: 'Im Archiv suchen' }).click();
    await schulleitung.getByRole('button', { name: `${wort} eins` }).click();
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await expect(detail).toContainText('Passt gut in die Projektwoche.');
    await detail.getByRole('button', { name: 'Aus dem Archiv holen' }).click();
    await expect(snackbar(schulleitung)).toContainText('ist wieder in der Liste');
});

test('Am Handy beginnt der Kalender heute, Früheres ist einen Tipp entfernt', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const tage = inTagen(60).slice(0, 7) === inTagen(61).slice(0, 7) ? 60 : 61; // beide im selben Monat
    const [gestern, heute] = [einmalig('Gestern'), einmalig('Heute')];
    await antrag(lehrkraft, gestern, tage);
    await antrag(lehrkraft, heute, tage + 1);

    const schulleitung = await handy(browser, 'admin');
    await schulleitung.clock.setFixedTime(new Date(`${inTagen(tage + 1)}T12:00:00Z`));
    await schulleitung.goto('/dashboard/kalender');
    const termin = (titel: string) => schulleitung.getByRole('link', { name: new RegExp(titel) });
    await expect(termin(heute)).toBeVisible();
    await expect(termin(gestern)).toBeHidden();
    await schulleitung.getByRole('button', { name: 'Frühere Termine anzeigen' }).click();
    await expect(termin(gestern)).toBeVisible();
    await schulleitung.getByRole('button', { name: 'Heute', exact: true }).click();
    await expect(termin(gestern)).toBeHidden();
});

test('Der Kalender zeigt den Termin im Monat und führt zum Antrag und zurück', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const titel = einmalig('Kalendertag');
    await antrag(lehrkraft, titel, 60);
    const monat = inTagen(60).slice(0, 7);

    for (const schulleitung of [await person(browser, 'admin'), await handy(browser, 'admin')]) {
        await schulleitung.goto(`/dashboard/kalender?monat=${monat}`);
        const termin = schulleitung.getByRole('link', { name: new RegExp(titel) });
        // Am großen Bildschirm im Raster, am Handy in der Liste: je Breite ist nur eines zu sehen.
        await termin.click();
        await expect(schulleitung.getByRole('region', { name: 'Gewählter Antrag' })).toContainText(titel);
        await schulleitung.goBack();
        await expect(schulleitung).toHaveURL(new RegExp(`monat=${monat}`));
        await expect(termin).toBeVisible();
    }
});
