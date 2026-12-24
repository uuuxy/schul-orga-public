// Textfelder nach Material 3 (docs/ERLEDIGT.md, Schritt 9): Die ruhende Beschriftung steht ohne
// eigenen Grund im Feld, die schwebende in einer Aussparung des Rahmens, und den Fokus zeigt der
// Rahmen selbst. Vorher lag hinter jeder Beschriftung ein Kasten in bg-surface, der auf anderem
// Grund hell dastand, und um das aktive Feld kam ein zweiter, eckiger Fokusring dazu.
import { expect, test } from '@playwright/test';
import { person } from './hilfen';

test('Textfeld: Beschriftung ohne Kasten, Aussparung im Rahmen, Fokus nur im eigenen Rahmen', async ({ browser }) => {
    // Im Dialog (surface-container-high), also auf anderem Grund als der Seite; das zweite Feld,
    // weil der Dialog das erste beim Öffnen fokussiert.
    const admin = await person(browser, 'admin');
    await admin.goto('/dashboard/einstellungen?bereich=lehrer');
    await admin.getByRole('button', { name: 'Lehrkraft hinzufügen' }).click();
    const dialog = admin.getByRole('dialog', { name: 'Lehrkraft hinzufügen' });
    const feld = dialog.getByLabel('Kürzel');
    await expect(dialog.getByLabel('E-Mail-Adresse')).toBeFocused();
    const huelle = dialog.locator('.m3-textfeld').filter({ has: admin.getByLabel('Kürzel') });
    const beschriftung = huelle.locator('label');
    const aussparung = huelle.locator('fieldset > legend');
    const breite = (ort: typeof beschriftung) => ort.evaluate((e) => e.getBoundingClientRect().width);

    // Ruhend: kein Grund hinter der Beschriftung, der Rahmen ohne Lücke.
    await expect(beschriftung).toHaveCSS('background-color', 'rgba(0, 0, 0, 0)');
    expect(await breite(aussparung)).toBeLessThan(1);

    // Aktiv: kein Ring am Eingabeelement, der Rahmen 2 px in Primary, die Lücke so breit wie die
    // schwebende Beschriftung (sie wächst in 100 ms auf).
    await feld.focus();
    await expect(feld).toHaveCSS('outline-style', 'none');
    await expect(huelle.locator('fieldset')).toHaveCSS('border-top-width', '2px');
    await expect.poll(async () => (await breite(aussparung)) - (await breite(beschriftung))).toBeGreaterThanOrEqual(0);

    // Ausgefüllt und verlassen: Beschriftung und Lücke bleiben oben.
    await feld.fill('MUE');
    await feld.blur();
    await expect.poll(() => breite(aussparung)).toBeGreaterThan(20);
});
