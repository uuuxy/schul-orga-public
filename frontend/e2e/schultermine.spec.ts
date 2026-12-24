// Schultermine je Kategorie (docs/ERLEDIGT.md, Schritt 9 „Aufräumen“): Ob die Anträge einer Kategorie
// unter „Termine nach Zweig“ und im Kalender-Export stehen, stellt die Schulleitung im Dialog der
// Kategorie ein, statt dass es fest im Code steht.
import { expect, test } from '@playwright/test';
import { apiPost, einmalig, inTagen, person, snackbar } from './hilfen';

test('Der Schalter „Schultermin“ entscheidet, was unter „Termine nach Zweig“ steht', async ({ browser }) => {
    const kategorie = einmalig('Elternabend');
    const titel = einmalig('Elternabend 7a');
    const admin = await person(browser, 'admin');

    await admin.goto('/dashboard/einstellungen?bereich=kategorien');
    await admin.getByRole('button', { name: 'Kategorie hinzufügen' }).click();
    const neu = admin.getByRole('dialog', { name: 'Neue Kategorie' });
    await neu.getByLabel('Name der Kategorie').fill(kategorie);
    await neu.getByText(/^Schultermin:/).click();
    await expect(neu.getByRole('switch', { name: /Schultermin/ })).toBeChecked();
    await neu.getByRole('button', { name: 'Erstellen' }).click();
    await expect(snackbar(admin)).toContainText(`Kategorie „${kategorie}“ angelegt`);
    const zeile = admin.getByRole('button', { name: `${kategorie} bearbeiten` });
    await expect(zeile).toContainText('Schultermin');

    const lehrkraft = await person(browser, 'mueller');
    await apiPost(lehrkraft, '/api/tasks', {
        title: titel, description: 'In der Aula.', category: kategorie, class: '7a',
        due_date: `${inTagen(30)}T00:00:00Z`,
    });
    await admin.goto('/dashboard/kalender/zweige');
    await expect(admin.getByText(titel).first()).toBeVisible();

    // Ausgeschaltet gehört die Kategorie nicht mehr zu den Schulterminen.
    await admin.goto('/dashboard/einstellungen?bereich=kategorien');
    await zeile.click();
    const dialog = admin.getByRole('dialog', { name: 'Kategorie bearbeiten' });
    await expect(dialog.getByRole('switch', { name: /Schultermin/ })).toBeChecked();
    await dialog.getByText(/^Schultermin:/).click();
    await expect(dialog.getByRole('switch', { name: /Schultermin/ })).not.toBeChecked();
    await dialog.getByRole('button', { name: 'Speichern' }).click();
    await expect(snackbar(admin)).toContainText(`Kategorie „${kategorie}“ gespeichert`);
    await expect(zeile).not.toContainText('Schultermin');
    await admin.goto('/dashboard/kalender/zweige');
    await expect(admin.getByRole('group', { name: 'Zeitraum' })).toBeVisible();
    await expect(admin.getByText(titel)).toHaveCount(0);
});
