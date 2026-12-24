// Die Stunden der Klassen 5 bis 10 ändert die Schulleitung je Jahrgang und Zweig. Sie gelten ab dem
// Schuljahr, das sie plant, und danach: Das laufende rechnet weiter wie bisher.
import { expect, test } from '@playwright/test';
import { apiPost, person, schuljahr, snackbar } from './hilfen';

test('Stunden der Klassen ändern gilt ab diesem Schuljahr, nicht für die davor', async ({ browser }) => {
    const leitung = await person(browser, 'admin');
    for (const n of [3, 4, 5]) {
        await apiPost(leitung, '/api/planung/klassen', { school_year: schuljahr(n), jahrgang: 7, zweig: 'R', anzahl: 1 }, 'PUT');
    }
    await leitung.goto(`/dashboard/planung?ansicht=klassen&jahr=${schuljahr(4)}`);
    const zeile = leitung.getByRole('button', { name: 'Jahrgang 7, Realschulzweig: 1 Klasse ändern' });
    await zeile.click();
    const dialog = leitung.getByRole('dialog', { name: 'Jahrgang 7, Realschulzweig' });
    await dialog.getByRole('button', { name: 'Stunden ändern' }).click();
    await expect(dialog).toContainText(`Sie gelten ab ${schuljahr(4)} und für die Schuljahre danach.`);
    const deutsch = dialog.getByLabel('Deutsch, Stunden');
    await expect(deutsch).toHaveValue('4');
    await expect(dialog.getByLabel('Latein, Stunden')).toHaveValue(''); // hat der Jahrgang nicht
    await deutsch.fill('6');
    await dialog.getByLabel('Musik, Stunden').fill('');
    await dialog.getByLabel('Latein, Stunden').fill('2');

    // Ungespeichertes geht nicht still verloren.
    await leitung.keyboard.press('Escape');
    await leitung.getByRole('dialog', { name: 'Änderungen verwerfen?' }).getByRole('button', { name: 'Abbrechen' }).click();
    await dialog.getByRole('button', { name: 'Speichern' }).click();
    await expect(snackbar(leitung)).toHaveText('Klassen gespeichert.');
    await expect(dialog).toHaveCount(0);

    // Im Cockpit zählen im Jahr davor die alten Stunden, ab diesem und danach die neuen.
    for (const [n, stunden, latein] of [[3, '4 Std.', 0], [4, '6 Std.', 1], [5, '6 Std.', 1]] as const) {
        await leitung.goto(`/dashboard/planung?ansicht=cockpit&jahr=${schuljahr(n)}`);
        await expect(leitung.getByRole('cell', { name: 'Deutsch, 7r1', exact: true })).toContainText(stunden);
        await expect(leitung.getByRole('cell', { name: 'Latein, 7r1', exact: true })).toHaveCount(latein);
    }
});
