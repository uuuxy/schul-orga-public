// Zwei arbeiten zur selben Zeit am selben Antrag: Niemand überschreibt still, was jemand anderes gerade
// entschieden, geändert oder notiert hat. Zwei Fenster der Verwaltung stehen für zwei Personen.
import { expect, test, type Browser, type Page } from '@playwright/test';
import { einmalig, person, raumaenderung, snackbar } from './hilfen';

const detail = (seite: Page) => seite.getByRole('region', { name: 'Gewählter Antrag' });

/** Ein Fenster der Schulleitung mit dem Antrag, auf Wunsch ohne Live-Verbindung: Es erfährt erst vom Server etwas. */
async function fenster(browser: Browser, id: number, ohneLive = false): Promise<Page> {
    const seite = await person(browser, 'admin');
    if (ohneLive) await seite.route('**/api/events', (r) => r.abort());
    await seite.goto(`/dashboard?antrag=${id}`);
    await expect(detail(seite).getByRole('button', { name: 'Genehmigen' })).toBeVisible();
    return seite;
}

async function genehmigen(seite: Page): Promise<void> {
    await detail(seite).getByRole('button', { name: 'Genehmigen' }).click();
    await seite.getByRole('dialog').getByRole('button', { name: 'Genehmigen' }).click();
    await expect(snackbar(seite)).toContainText('genehmigt');
}

test('Entscheidet jemand anderes zuerst, sagt es der Dialog; umgekehrt wird es nur bewusst', async ({ browser }) => {
    const id = await raumaenderung(await person(browser, 'mueller'), einmalig('Raum'));
    const seite = await fenster(browser, id);
    await detail(seite).getByRole('button', { name: 'Ablehnen' }).click();
    const dialog = seite.getByRole('dialog', { name: 'Antrag ablehnen?' });
    const begruendung = dialog.getByLabel('Begründung (freiwillig)');
    await begruendung.fill('Der Raum ist belegt.');
    await expect(dialog.getByRole('alert')).toHaveCount(0);

    await genehmigen(await fenster(browser, id));
    await expect(dialog.getByRole('alert')).toHaveText('Jemand anderes hat den Antrag inzwischen genehmigt.');
    await expect(begruendung).toHaveValue('Der Raum ist belegt.');
    await expect(detail(seite), 'der Antrag bleibt offen').toContainText('Genehmigt');

    await dialog.getByRole('button', { name: 'Trotzdem ablehnen' }).click();
    await expect(snackbar(seite)).toContainText('abgelehnt');
    await seite.goto(`/dashboard?reiter=alle&antrag=${id}`);
    await expect(detail(seite)).toContainText('Der Raum ist belegt.');
    await expect(detail(seite).getByRole('button', { name: 'Doch genehmigen' })).toBeVisible();
});

test('Auch ein Fenster, das nichts davon weiß, kehrt die Entscheidung nicht um', async ({ browser }) => {
    const id = await raumaenderung(await person(browser, 'mueller'), einmalig('Raum'));
    const seite = await fenster(browser, id, true);
    await genehmigen(await fenster(browser, id));

    await detail(seite).getByRole('button', { name: 'Ablehnen' }).click();
    const dialog = seite.getByRole('dialog', { name: 'Antrag ablehnen?' });
    await dialog.getByRole('button', { name: 'Ablehnen' }).click();
    await expect(snackbar(seite)).toContainText('Jemand anderes hat den Antrag inzwischen entschieden');
    await expect(dialog.getByText('Jemand anderes hat den Antrag inzwischen genehmigt.')).toBeVisible();
    await dialog.getByRole('button', { name: 'Abbrechen' }).click();
    await expect(detail(seite)).toContainText('Genehmigt');
});

test('Eine Sammelentscheidung lässt stehen, was inzwischen anders entschieden ist', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const wort = einmalig('Raum');
    const [erster] = [await raumaenderung(lehrkraft, `${wort} a`), await raumaenderung(lehrkraft, `${wort} b`)];
    const seite = await person(browser, 'admin');
    await seite.route('**/api/events', (r) => r.abort());
    await seite.goto('/dashboard?reiter=alle');
    await seite.getByRole('searchbox', { name: 'Anträge durchsuchen' }).fill(wort);
    await expect(seite.getByRole('main').getByText('2 Anträge', { exact: true })).toBeVisible();
    await seite.getByRole('checkbox', { name: 'Alle sichtbaren Anträge auswählen' }).check();
    await genehmigen(await fenster(browser, erster));

    const leiste = seite.getByRole('toolbar', { name: 'Ausgewählte Anträge' });
    await leiste.getByRole('button', { name: 'Ablehnen' }).click();
    await seite.getByRole('dialog', { name: '2 Anträge ablehnen?' }).getByRole('button', { name: 'Ablehnen' }).click();
    await expect(snackbar(seite)).toContainText('1 Antrag abgelehnt, 1 Antrag nicht: Jemand anderes war schneller.');
    await expect(leiste).toContainText('1 ausgewählt');
    await expect(seite.getByRole('row', { name: new RegExp(`${wort} a`) })).toContainText('Genehmigt');
    await expect(seite.getByRole('row', { name: new RegExp(`${wort} b`) })).toContainText('Abgelehnt');

    // Wer danach bewusst beide genehmigt, erfährt vorher, dass eine Ablehnung dabei ist.
    await seite.getByRole('checkbox', { name: 'Alle sichtbaren Anträge auswählen' }).check();
    await leiste.getByRole('button', { name: 'Genehmigen' }).click();
    const dialog = seite.getByRole('dialog', { name: '2 Anträge genehmigen?' });
    await expect(dialog).toContainText('1 davon ist bisher abgelehnt.');
    await dialog.getByRole('button', { name: 'Genehmigen' }).click();
    await expect(snackbar(seite)).toContainText('2 Anträge genehmigt');
});

test('Ändern zwei denselben Antrag, bleibt beides erhalten', async ({ browser }) => {
    const raum = einmalig('Raum');
    const lehrkraft = await person(browser, 'mueller');
    const id = await raumaenderung(lehrkraft, raum);
    await lehrkraft.goto(`/antrag/${id}/bearbeiten`);
    await lehrkraft.getByLabel('Grund').fill('Beamer und Ton defekt');

    const leitung = await person(browser, 'admin');
    await leitung.goto(`/antrag/${id}/bearbeiten?zurueck=/dashboard`);
    const anderer = einmalig('Aula');
    await leitung.getByLabel('Wunschraum').fill(anderer);
    await leitung.getByRole('button', { name: 'Änderungen speichern' }).click();
    await expect(snackbar(leitung)).toContainText('Änderungen gespeichert');

    // Die Lehrkraft sieht erst, was sich geändert hat, und speichert dann beides.
    await lehrkraft.getByRole('button', { name: 'Änderungen speichern' }).click();
    await expect(lehrkraft.getByRole('alert')).toContainText('Jemand anderes hat den Antrag inzwischen geändert (Neuer Raum).');
    await expect(lehrkraft.getByLabel('Wunschraum')).toHaveValue(anderer);
    await expect(lehrkraft.getByLabel('Grund')).toHaveValue('Beamer und Ton defekt');
    await lehrkraft.getByRole('button', { name: 'Änderungen speichern' }).click();
    await expect(snackbar(lehrkraft)).toContainText('Änderungen gespeichert');

    await leitung.goto(`/dashboard?antrag=${id}`);
    await expect(detail(leitung)).toContainText(anderer);
    await expect(detail(leitung)).toContainText('Beamer und Ton defekt');
});

test('Schreiben zwei zugleich interne Notizen, stehen beide da', async ({ browser }) => {
    const id = await raumaenderung(await person(browser, 'mueller'), einmalig('Raum'));
    const [eins, zwei] = [await fenster(browser, id), await fenster(browser, id)];
    const notizen = (seite: Page) => detail(seite).getByRole('textbox', { name: 'Interne Notizen' });
    await notizen(eins).fill('Hausmeister fragen');
    await notizen(zwei).fill('Bus bestellt');
    for (const seite of [eins, zwei]) {
        await expect(notizen(seite)).toHaveValue(/Hausmeister fragen/);
        await expect(notizen(seite)).toHaveValue(/Bus bestellt/);
    }
    await eins.reload();
    await expect(notizen(eins)).toHaveValue(/^(Hausmeister fragen\nBus bestellt|Bus bestellt\nHausmeister fragen)$/);
});
