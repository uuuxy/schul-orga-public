// Die Oberstufe plant Kurse statt Klassen (docs/OFFEN.md, 24.12.2026): Die Schulleitung trägt je Fach
// ein, wie viele es gibt, daraus werden die Spalten der Matrix. Dort läuft alles wie bei den Klassen.
import { expect, test } from '@playwright/test';
import { abfrageLaeuft, fachHinzufuegen, kollegium, person, schuljahr, snackbar } from './hilfen';

test('Kurse der Oberstufe eintragen, wünschen, zuteilen und wieder streichen', async ({ browser }) => {
    test.setTimeout(60_000);
    await kollegium(browser, 'oswald');
    const oswald = await person(browser, 'oswald');
    const leitung = await person(browser, 'admin');
    await abfrageLaeuft(leitung);

    // Eintragen wie in einer Tabelle: Die Eingabetaste geht ins Feld darunter.
    await leitung.getByRole('link', { name: 'Klassen und Kurse bearbeiten' }).click();
    const q1 = leitung.getByRole('button', { name: /^Jahrgang 12 \(Q1\/Q2\)/ });
    await expect(q1).toContainText('Noch keine Kurse');
    await q1.click();
    const kurse = leitung.getByRole('dialog', { name: 'Jahrgang 12 (Q1/Q2)' });
    await kurse.getByLabel('Tutorien').fill('1');
    await kurse.getByLabel('Biologie, Leistungskurse').focus();
    await leitung.keyboard.press('Enter');
    await expect(kurse.getByLabel('Chemie, Leistungskurse')).toBeFocused();
    await leitung.keyboard.type('1x'); // nur Ziffern bleiben
    await expect(kurse.getByLabel('Chemie, Leistungskurse')).toHaveValue('1');
    await kurse.getByLabel('Chemie, Grundkurse').fill('2');
    await expect(kurse.getByRole('row', { name: /^Zusammen/ })).toHaveText(/3\s*1/);
    await kurse.getByRole('button', { name: 'Speichern' }).click();
    await expect(snackbar(leitung)).toHaveText('Kurse gespeichert.');
    await expect(q1).toHaveAccessibleName('Jahrgang 12 (Q1/Q2): 4 Kurse ändern');

    // Die Lehrkraft sieht die Stunden jedes Kurses und wünscht sich den Leistungskurs.
    const lk = 'Chemie, 12LK1';
    await fachHinzufuegen(oswald, 'Chemie', lk);
    await expect(oswald.getByRole('cell', { name: lk, exact: true })).toContainText('5 Std.');
    await expect(oswald.getByRole('cell', { name: 'Chemie, 12GK2', exact: true })).toContainText('3 Std.');
    await expect(oswald.getByRole('columnheader', { name: '12GK3' })).toHaveCount(0);
    // Das Tutorium 12T1 steht unter dem ersten Grundkurs, nicht in einer Spalte für sich.
    await expect(oswald.getByRole('columnheader', { name: '12T1' })).toHaveCount(0);
    await expect(oswald.getByRole('cell', { name: 'Tutorium, 12T1', exact: true })).toContainText('1 Std.');
    await oswald.getByRole('button', { name: `${lk}: Wunsch eintragen` }).click();
    await oswald.getByRole('menuitemradio', { name: 'Sehr gern' }).click();
    await expect(oswald.getByRole('cell', { name: lk, exact: true }).getByRole('listitem')).toHaveCount(1);

    await leitung.goto(`/dashboard/planung?ansicht=cockpit&jahr=${schuljahr()}`);
    await leitung.getByLabel('Zweig', { exact: true }).selectOption('Oberstufe');
    await expect(leitung.getByLabel('Jahrgang', { exact: true })).toHaveValue('12');
    // Zu sehen ist die Zuteilung sofort, gespeichert einen Augenblick später.
    const gespeichert = leitung.waitForResponse((r) => r.url().includes('/planung/zuteilungen') && r.request().method() === 'POST' && r.ok());
    await leitung.getByRole('listitem', { name: /^OSW,/ }).first().dragTo(leitung.getByRole('cell', { name: lk, exact: true }));
    await expect(leitung.getByRole('listitem', { name: 'OSW, zugeteilt' })).toBeVisible();
    await gespeichert;

    // Ein Kurs mit Einträgen verschwindet nicht still.
    await leitung.goto(`/dashboard/planung?ansicht=klassen&jahr=${schuljahr()}`);
    await q1.click();
    for (const feld of ['Tutorien', 'Chemie, Grundkurse', 'Chemie, Leistungskurse']) await kurse.getByLabel(feld).fill('');
    await kurse.getByRole('button', { name: 'Speichern' }).click();
    const frage = leitung.getByRole('dialog', { name: 'Kurse trotzdem löschen?' });
    await expect(frage).toContainText('Zu Chemie 12LK1 gibt es schon 1 Wunsch und 1 Zuteilung.');
    await frage.getByRole('button', { name: 'Löschen' }).click();
    await expect(q1).toContainText('Noch keine Kurse');
});
