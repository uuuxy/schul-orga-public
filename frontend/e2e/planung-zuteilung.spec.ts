// Eine Zuteilung ist kein Wunsch (docs/ERLEDIGT.md, Schritt 5). Früher legte das Zuteilen im
// Cockpit einen Wunsch mit Stufe 1 im Namen der Lehrkraft an: Das Kollegium sah einen Wunsch, den
// es nie gab, und damit den Arbeitsstand der Schulleitung vor der Veröffentlichung.
import { expect, test } from '@playwright/test';
import { abfrageLaeuft, fachHinzufuegen, kollegium, person } from './hilfen';

const ZELLE = 'Deutsch, 5f1';

test('Die Schulleitung teilt zu: im Cockpit gefüllt, bei der Lehrkraft kein Wunsch', async ({ browser }) => {
    await kollegium(browser, 'weber');
    const weber = await person(browser, 'weber');
    const schulleitung = await person(browser, 'admin');
    await abfrageLaeuft(schulleitung);
    await schulleitung.getByRole('link', { name: 'Cockpit öffnen' }).click();

    const zelle = schulleitung.getByRole('cell', { name: ZELLE, exact: true });
    await schulleitung.getByRole('listitem', { name: /^WEB,/ }).dragTo(zelle);
    const chip = zelle.getByRole('listitem', { name: 'WEB, zugeteilt' });
    await expect(chip).toBeVisible();

    await fachHinzufuegen(weber, 'Deutsch', ZELLE);
    await expect(weber.getByRole('cell', { name: ZELLE, exact: true }).getByText('WEB')).toHaveCount(0);

    await schulleitung.reload();
    await expect(chip).toBeVisible();
    // Der Chip verschwindet sofort, gespeichert ist es erst mit der Antwort: So lange nicht neu laden.
    const gespeichert = schulleitung.waitForResponse((r) => r.request().method() === 'DELETE' && r.ok());
    await chip.getByRole('button', { name: 'Zuteilung von WEB entfernen' }).click();
    await expect(chip).toHaveCount(0);
    await gespeichert;
    await schulleitung.reload();
    await expect(zelle).toBeVisible();
    await expect(chip).toHaveCount(0);
});
