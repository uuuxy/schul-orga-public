// Das Cockpit ohne Maus (docs/ERLEDIGT.md, Schritt 5). Früher teilte nur das Ziehen jede Lehrkraft
// zu: Mit Tastatur und Finger ging es nicht, und am Handy verdeckte die Lehrkräfte-Leiste die Matrix.
import { expect, test } from '@playwright/test';
import { abfrageLaeuft, fachHinzufuegen, handy, kollegium, person, snackbar } from './hilfen';

const ZELLE = 'Kunst, 5f1';

test('Mit der Tastatur: Pfeile wandern durch die Matrix, das Menü teilt zu und entfernt', async ({ browser }) => {
    await kollegium(browser, 'igel', 'hase');
    const igel = await person(browser, 'igel');
    const leitung = await person(browser, 'admin');
    await abfrageLaeuft(leitung);
    await fachHinzufuegen(igel, 'Kunst', ZELLE);
    await igel.getByRole('button', { name: `${ZELLE}: Wunsch eintragen` }).press('Enter');
    await expect(igel.getByRole('menuitemradio', { name: 'Sehr gern' })).toBeFocused();
    await igel.keyboard.press('ArrowDown');
    await igel.keyboard.press('Enter');
    await expect(igel.getByRole('cell', { name: ZELLE, exact: true }).getByRole('listitem', { name: 'IGE, Wunsch Gern' })).toBeVisible();

    await leitung.goto('/dashboard/planung?ansicht=cockpit');
    await leitung.getByLabel('Zweig', { exact: true }).selectOption('Förderstufe');
    const knopf = leitung.getByRole('button', { name: `${ZELLE}: zuteilen` });
    const zelle = leitung.getByRole('cell', { name: ZELLE, exact: true });
    await expect(zelle.getByRole('listitem', { name: 'IGE, Wunsch Gern' })).toBeVisible();
    // Tab hält einmal in der Matrix, die Pfeile gehen weiter.
    await expect(leitung.locator('td button[data-zelle][tabindex="0"]')).toHaveCount(1);
    await knopf.focus();
    await leitung.keyboard.press('ArrowDown');
    await expect(knopf).not.toBeFocused();
    await leitung.keyboard.press('ArrowUp');
    await expect(knopf).toBeFocused();

    await leitung.keyboard.press('Enter');
    await expect(leitung.getByRole('menuitem', { name: 'IGE zuteilen (Gern)' })).toBeFocused();
    await leitung.keyboard.press('Escape');
    await expect(knopf).toBeFocused();
    await leitung.keyboard.press('Enter');
    await expect(leitung.getByRole('menuitem', { name: 'IGE zuteilen (Gern)' })).toBeFocused();
    await leitung.keyboard.press('ArrowDown');
    await expect(leitung.getByRole('menuitem', { name: 'Andere Lehrkraft zuteilen …' })).toBeFocused();
    await leitung.keyboard.press('Enter');
    const blatt = leitung.getByRole('dialog', { name: 'Lehrkraft zuteilen' });
    await expect(blatt).toContainText(ZELLE);
    // Wer sich die Zelle wünscht, steht oben.
    await expect(blatt.getByRole('listitem').first()).toContainText('IGE');
    await blatt.getByRole('searchbox', { name: 'Lehrkraft suchen' }).fill('has');
    await expect(blatt.getByRole('listitem')).toHaveCount(1);
    await blatt.getByRole('listitem').getByRole('button').press('Enter');
    await expect(blatt).toHaveCount(0);
    const chip = zelle.getByRole('listitem', { name: 'HAS, zugeteilt' });
    await expect(chip).toBeVisible();
    await expect(knopf).toBeFocused();

    await leitung.keyboard.press('Enter');
    // Erst das offene Menü, dann die Taste: Der Fokus springt beim Öffnen auf den ersten Eintrag.
    await expect(leitung.getByRole('menuitem', { name: 'IGE zuteilen (Gern)' })).toBeFocused();
    await leitung.getByRole('menuitem', { name: 'Zuteilung von HAS entfernen' }).press('Enter');
    await expect(chip).toHaveCount(0);
});

test('Am Handy: erst die Matrix, die Lehrkräfte als Blatt, zuteilen mit dem Finger', async ({ browser }) => {
    await kollegium(browser, 'dachs');
    const leitung = await handy(browser, 'admin');
    await abfrageLaeuft(leitung);
    await leitung.goto('/dashboard/planung?ansicht=cockpit');
    await leitung.getByLabel('Zweig', { exact: true }).selectOption('Förderstufe');
    const zelle = leitung.getByRole('cell', { name: 'Musik, 5f1', exact: true });
    await expect(zelle).toBeVisible();
    await expect(leitung.getByRole('list', { name: 'Lehrkräfte' })).toHaveCount(0);

    await leitung.getByRole('button', { name: 'Mehr Aktionen' }).tap();
    await leitung.getByRole('menuitem', { name: 'Lehrkräfte einblenden' }).tap();
    const lehrkraefte = leitung.getByRole('dialog', { name: 'Lehrkräfte' });
    await lehrkraefte.getByRole('listitem', { name: /^DAC,/ }).tap();
    await expect(lehrkraefte).toHaveCount(0);
    const dossier = leitung.getByRole('complementary', { name: /DAC/ });
    await expect(dossier).toBeInViewport();
    await dossier.getByRole('button', { name: 'Dossier schließen' }).tap();

    await zelle.tap();
    await leitung.getByRole('menuitem', { name: 'Andere Lehrkraft zuteilen …' }).tap();
    await leitung.getByRole('dialog', { name: 'Lehrkraft zuteilen' }).getByRole('listitem', { name: /^DAC,/ }).tap();
    const chip = zelle.getByRole('listitem', { name: 'DAC, zugeteilt' });
    await expect(chip).toBeVisible();
    // Auch auf dem Kürzel gilt der Tipp der Zelle; das kleine ✕ träfe kein Finger.
    await expect(chip.getByRole('button')).toHaveCount(0);
    const auf = (await chip.boundingBox())!;
    await leitung.touchscreen.tap(auf.x + auf.width / 2, auf.y + auf.height / 2);
    await expect(leitung.getByRole('menuitem', { name: 'Dossier von DAC' })).toBeVisible();
    await leitung.getByRole('menuitem', { name: 'Zuteilung von DAC entfernen' }).tap();
    await expect(chip).toHaveCount(0);
});

// Bis zum 24.12.2026 war im Vollbild nur die Matrix zu sehen: Lehrkräfte, Dossier und Meldungen fehlten.
test('Im Vollbild gehen auch die Lehrkräfte, das Dossier und die Meldungen', async ({ browser }) => {
    await kollegium(browser, 'otter');
    const leitung = await person(browser, 'admin');
    await abfrageLaeuft(leitung);
    await leitung.goto('/dashboard/planung?ansicht=cockpit');
    await leitung.getByLabel('Zweig', { exact: true }).selectOption('Förderstufe');
    await leitung.getByRole('button', { name: 'Vollbild' }).click();
    await expect(leitung.getByRole('button', { name: 'Vollbild beenden' })).toBeVisible();

    await leitung.getByRole('listitem', { name: /^OTT,/ }).click();
    const dossier = leitung.getByRole('complementary', { name: 'Dossier OTT' });
    await dossier.getByRole('button', { name: 'Dossier schließen' }).click();
    await expect(dossier).toBeHidden();

    // Eine Zuteilung scheitert: Die Meldung steht da und lässt sich schließen.
    await leitung.route('**/api/planung/zuteilungen', (route) => route.abort());
    await leitung.getByRole('cell', { name: 'Musik, 5f1', exact: true }).click();
    await leitung.getByRole('menuitem', { name: 'Andere Lehrkraft zuteilen …' }).click();
    await leitung.getByRole('dialog', { name: 'Lehrkraft zuteilen' }).getByRole('listitem', { name: /^OTT,/ }).click();
    await expect(snackbar(leitung)).toContainText('Keine Verbindung zum Server.');
    await leitung.getByRole('button', { name: 'Meldung schließen' }).click();

    // Wer das Cockpit verlässt, verlässt auch das Vollbild.
    await leitung.getByRole('link', { name: 'Zurück zur Planung' }).click();
    await expect(leitung.getByRole('link', { name: 'Cockpit öffnen' })).toBeVisible();
    await expect.poll(() => leitung.evaluate(() => document.fullscreenElement === null)).toBe(true);
});

test('Der Import der Fächer nennt, was ein Tippfehler sein kann, und führt zum Kollegium', async ({ browser }) => {
    const leitung = await person(browser, 'admin');
    const antwort = { lehrkraefte: 2, zuordnungen: 3, unbekannt: ['Zauberei'], neu: ['MUR', 'XQZ'] };
    await leitung.route('**/api/planung/faecher/import', (anfrage) => anfrage.fulfill({ json: antwort }));
    await leitung.goto('/dashboard/planung');
    await leitung.getByRole('button', { name: 'Fächer importieren' }).click();
    const dialog = leitung.getByRole('dialog', { name: 'Fächer importieren' });
    await dialog.getByLabel('Liste der Fächer').setInputFiles({ name: 'faecher.xlsx', mimeType: 'application/zip', buffer: Buffer.from('PK') });
    await dialog.getByRole('button', { name: 'Importieren' }).click();
    await expect(dialog.getByRole('status')).toContainText('sie fehlen: Zauberei');
    await expect(dialog.getByRole('status')).toContainText('ohne E-Mail-Adresse: MUR, XQZ');
    await dialog.getByRole('link', { name: 'Einstellungen → Lehrkräfte' }).click();
    await expect(leitung.getByRole('heading', { name: 'Lehrkräfte' })).toBeVisible();
    await expect(dialog).toHaveCount(0);
});
