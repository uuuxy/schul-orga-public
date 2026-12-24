// Lehrkräfte ändern ihren Antrag über das Formular, mit dem sie ihn gestellt haben; die
// Schulleitung nutzt denselben Weg (docs/ERLEDIGT.md, Schritt 8). Die Änderung steht im Verlauf, wer
// schon geantwortet hat, erfährt es und kann seine Antwort ändern. Nach der Entscheidung ändert
// niemand mehr etwas.
import { expect, test, type Page } from '@playwright/test';
import { einmalig, mailsAn, pdfHochladen, person, raumaenderung, snackbar, stelleAntwortet, stelleBeteiligen } from './hilfen';

async function entscheiden(schulleitung: Page, id: number): Promise<void> {
    const csrf = (await schulleitung.context().cookies()).find((c) => c.name === 'csrf_token')?.value ?? '';
    const antwort = await schulleitung.request.patch(`/api/tasks/${id}/status`, { data: { status: 'Approved' }, headers: { 'X-CSRF-Token': csrf } });
    expect(antwort.ok()).toBe(true);
}

test('Die Lehrkraft ändert ihren Antrag im Formular; die Stelle erfährt es und ändert ihre Antwort', async ({ browser }) => {
    const raum = einmalig('Raum');
    const name = `hausmeister-${Date.now().toString(36)}`;
    const lehrkraft = await person(browser, 'mueller');
    const id = await raumaenderung(lehrkraft, raum);
    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', `${name}@schule.test`);
    const hausmeister = await person(browser, name);
    await hausmeister.goto('/meine-freigaben');
    await stelleAntwortet(hausmeister.getByRole('listitem', { name: `Raumänderung: ${raum}` }), 'Zustimmen');

    // Das Formular öffnet mit allem, was gespeichert ist; die Antragsart bleibt.
    await lehrkraft.goto('/meine-antraege');
    await lehrkraft.getByRole('listitem').filter({ hasText: raum }).getByRole('link', { name: 'Bearbeiten' }).click();
    await expect(lehrkraft.getByRole('heading', { name: 'Antrag bearbeiten' })).toBeVisible();
    await expect(lehrkraft.getByText('Raumänderung, Antrag von mueller@schule.test')).toBeVisible();
    await expect(lehrkraft.getByLabel('Wunschraum')).toHaveValue(raum);
    await expect(lehrkraft.getByLabel('Grund')).toHaveValue('Beamer defekt');
    const neuerRaum = einmalig('Raum');
    await lehrkraft.getByLabel('Wunschraum').fill(neuerRaum);
    await lehrkraft.getByRole('button', { name: 'Änderungen speichern' }).click();

    await expect(lehrkraft).toHaveURL(/\/meine-antraege$/);
    await expect(snackbar(lehrkraft)).toContainText('Änderungen gespeichert');
    const karte = lehrkraft.getByRole('listitem').filter({ hasText: `Raumänderung: ${neuerRaum}` });
    await expect(karte).toContainText('Lehrkraft – geändert: Titel, Angaben');

    // Der Hausmeister hatte schon zugestimmt: Er bekommt eine Mail, die Lehrkraft nicht.
    const anHausmeister = `${name}@schule.test`;
    await expect.poll(() => mailsAn(id, anHausmeister)).toContain('Die Lehrkraft hat den Antrag geändert: Titel, Angaben.');
    expect(mailsAn(id, anHausmeister)).toContain('Passt Ihre Antwort noch?');
    expect(mailsAn(id, 'mueller@schule.test')).not.toContain('Antrag geändert');

    // Er sieht die Änderung unter „Meine Freigaben“ und nimmt seine Zustimmung zurück.
    await hausmeister.goto('/meine-freigaben');
    const freigabe = hausmeister.getByRole('listitem', { name: `Raumänderung: ${neuerRaum}` });
    await expect(freigabe).toContainText('Lehrkraft – geändert: Titel, Angaben');
    await freigabe.getByRole('region', { name: 'Ihre Antwort' }).getByRole('button', { name: 'Antwort ändern' }).click();
    await stelleAntwortet(freigabe, 'Einwand', 'Der neue Raum ist belegt.');

    // Nach der Entscheidung: kein „Bearbeiten“ mehr, weder in der Liste noch über die Adresse.
    await entscheiden(schulleitung, id);
    await lehrkraft.reload();
    await expect(karte).toContainText('Genehmigt');
    await expect(karte.getByRole('link', { name: 'Bearbeiten' })).toHaveCount(0);
    expect((await lehrkraft.request.get(`/api/tasks/${id}/formular`)).status()).toBe(409);
    await lehrkraft.goto(`/antrag/${id}/bearbeiten`);
    await expect(lehrkraft.getByText('Über den Antrag ist schon entschieden.')).toBeVisible();
});

test('Die Schulleitung bearbeitet im Formular, entfernt einen Anhang und kommt zum Antrag zurück', async ({ browser }) => {
    const raum = einmalig('Raum');
    const lehrkraft = await person(browser, 'mueller');
    const id = await raumaenderung(lehrkraft, raum, [await pdfHochladen(lehrkraft, 'plan.pdf'), await pdfHochladen(lehrkraft, 'alt.pdf')]);

    const schulleitung = await person(browser, 'admin');
    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await detail.getByRole('link', { name: 'Bearbeiten' }).click();
    await expect(schulleitung.getByRole('heading', { name: 'Antrag bearbeiten' })).toBeVisible();
    await expect(schulleitung.getByText('Antrag von mueller@schule.test')).toBeVisible();
    await schulleitung.getByLabel('Grund').fill('Beamer und Ton defekt');
    await schulleitung.getByRole('button', { name: 'alt.pdf entfernen' }).click();
    await schulleitung.getByRole('button', { name: 'Änderungen speichern' }).click();

    await expect(schulleitung).toHaveURL(new RegExp(`/dashboard\\?reiter=alle&antrag=${id}$`));
    await expect(snackbar(schulleitung)).toContainText('Änderungen gespeichert');
    await expect(detail).toContainText('Schulleitung – geändert: Angaben, 1 Anhang entfernt');
    await expect.poll(() => mailsAn(id, 'mueller@schule.test')).toContain('Die Schulleitung hat Ihren Antrag geändert: Angaben, 1 Anhang entfernt.');

    // Was das Formular nicht ändert, bleibt: wer ihn gestellt hat, die übrigen Angaben, plan.pdf.
    const liste = await (await schulleitung.request.get('/api/tasks?per_page=100')).json();
    const antrag = (Array.isArray(liste) ? liste : liste.data).find((a: { id: number }) => a.id === id);
    expect(antrag.requestor_email).toBe('mueller@schule.test');
    expect(antrag.details).toContain('Beamer und Ton defekt');
    expect(antrag.details).toContain(raum);
    expect(antrag.attachments.map((a: { filename: string }) => a.filename)).toEqual(['plan.pdf']);

    // Entschieden ist nicht mehr bearbeitbar: Der Link verschwindet.
    await detail.getByRole('button', { name: 'Genehmigen' }).click();
    await schulleitung.getByRole('dialog').getByRole('button', { name: 'Genehmigen' }).click();
    await expect(detail.getByRole('button', { name: 'Wieder öffnen' })).toBeVisible();
    await expect(detail.getByRole('link', { name: 'Bearbeiten' })).toHaveCount(0);
});

test('Kommt die Entscheidung dem Zurückziehen zuvor, nennt die Meldung den Grund', async ({ browser }) => {
    const raum = einmalig('Raum');
    const lehrkraft = await person(browser, 'mueller');
    const id = await raumaenderung(lehrkraft, raum);
    await lehrkraft.goto('/meine-antraege');
    const karte = lehrkraft.getByRole('listitem').filter({ hasText: raum });
    await karte.getByRole('button', { name: 'Zurückziehen' }).click();
    await entscheiden(await person(browser, 'admin'), id);
    await lehrkraft.getByRole('dialog').getByRole('button', { name: 'Zurückziehen' }).click();
    await expect(snackbar(lehrkraft)).toContainText('Über den Antrag ist schon entschieden.');
    await expect(karte).toContainText('Genehmigt');
});
