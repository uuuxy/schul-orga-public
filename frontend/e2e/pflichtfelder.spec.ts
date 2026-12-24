// Pflichtfelder (docs/ERLEDIGT.md, Schritt 9): Leeres Absenden zeigt an jedem Feld, was fehlt, alle
// auf einmal, statt der Sprechblase des Browsers am ersten Feld. Das Datum prüft auch der Server.
import { expect, test } from '@playwright/test';
import { abschicken, antragsart, einmalig, inTagen, person, snackbar } from './hilfen';

test('Leeres Absenden: jedes Pflichtfeld sagt, was fehlt, der Fokus steht im ersten', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    await antragsart(lehrkraft, 'Sonstiges');
    await abschicken(lehrkraft);

    const fehlt = lehrkraft.getByText('Bitte ausfüllen.', { exact: true });
    await expect(fehlt).toHaveCount(4);
    for (const feld of ['#title', '#class', '#date', '#description']) {
        await expect(lehrkraft.locator(feld)).toHaveAccessibleDescription('Bitte ausfüllen.');
    }
    await expect(lehrkraft.locator('#title')).toBeFocused();

    // Was ausgefüllt ist, verliert seinen Fehler sofort, ohne neues Absenden.
    await lehrkraft.locator('#title').fill(einmalig('Pflichtfelder'));
    await expect(fehlt).toHaveCount(3);
    await expect(lehrkraft.locator('#title')).toHaveAttribute('aria-invalid', 'false');
    await expect(lehrkraft.getByText('Antrag eingereicht')).toHaveCount(0);
});

test('Bestätigungen sind Pflicht und melden sich mit den übrigen Feldern', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');

    // Unterrichtsbesuch: vorher nur ein Hinweis oben, und die übrigen Felder schwiegen.
    await antragsart(lehrkraft, 'Unterrichtsbesuch');
    await abschicken(lehrkraft);
    await expect(lehrkraft.getByText('Bitte bestätigen.', { exact: true })).toHaveCount(2);
    await expect(lehrkraft.locator('#date')).toHaveAccessibleDescription('Bitte ausfüllen.');
    // Angehakt wird über die Beschriftung, wie mit dem Finger; das Kästchen selbst ist gezeichnet.
    const klassen = lehrkraft.getByRole('checkbox', { name: /betroffene Klassen/ });
    await lehrkraft.locator('label', { has: klassen }).click();
    await expect(klassen).toBeChecked();
    await expect(lehrkraft.getByText('Bitte bestätigen.', { exact: true })).toHaveCount(1);
    // Den Vorlauf von drei Unterrichtstagen sagt das Datum selbst, nicht erst der Server.
    await lehrkraft.locator('#date').fill(inTagen(1));
    await expect(lehrkraft.locator('#date')).toHaveAccessibleDescription(/^Frühestens am .*drei Unterrichtstage Vorlauf\.$/);
    await lehrkraft.locator('#date').fill(inTagen(14));
    await expect(lehrkraft.locator('#date')).toHaveAttribute('aria-invalid', 'false');

    // Tagesexkursion: Beide Bestätigungen verlangt der Server; vorher sagte das Formular nichts.
    await antragsart(lehrkraft, 'Tagesexkursion');
    await abschicken(lehrkraft);
    await expect(lehrkraft.getByRole('checkbox', { name: /Qualifikationen/ })).toHaveAccessibleDescription('Bitte bestätigen.');
    await expect(lehrkraft.getByRole('checkbox', { name: /Klassenarbeitsplan/ })).toHaveAccessibleDescription('Bitte bestätigen.');
});

test('Die Veranstaltung fragt die Bestätigungen des Ausflugs nicht ab und geht ohne sie durch', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    await antragsart(lehrkraft, 'Veranstaltung');
    // „Presse informieren“ stand bis zum 22.11. im Kasten mit den Bestätigungen des Ausflugs.
    await expect(lehrkraft.getByRole('checkbox', { name: /Presse informieren/ })).toBeVisible();
    await expect(lehrkraft.getByRole('checkbox', { name: /Qualifikationen|Klassenarbeitsplan/ })).toHaveCount(0);
    await lehrkraft.locator('#title').fill(einmalig('Schulkonzert'));
    await lehrkraft.locator('#date').fill(inTagen(30));
    await abschicken(lehrkraft);
    await expect(lehrkraft.getByText('Antrag eingereicht')).toBeVisible();
});

test('Was fehlt, sagt notfalls auch der Server', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    await antragsart(lehrkraft, 'Sonstiges');
    await lehrkraft.locator('#title').fill(einmalig('Ohne Datum'));
    await lehrkraft.locator('#class').fill('5a');
    await lehrkraft.locator('#description').fill('Absichtlich ohne Datum.');

    // Ohne die Pflicht im Browser, als hätte ein Programm sie umgangen.
    await lehrkraft.locator('#date').evaluate((feld) => feld.removeAttribute('required'));
    await abschicken(lehrkraft);
    await expect(snackbar(lehrkraft)).toContainText('Das Datum fehlt.');
    await expect(lehrkraft.getByText('Antrag eingereicht')).toHaveCount(0);
});

test('Auch in den Einstellungen sagt jedes Pflichtfeld selbst, was fehlt', async ({ browser }) => {
    const admin = await person(browser, 'admin');
    await admin.goto('/dashboard/einstellungen?bereich=lehrer');
    await admin.getByRole('button', { name: 'Lehrkraft hinzufügen' }).click();
    await admin.getByRole('dialog', { name: 'Lehrkraft hinzufügen' }).getByRole('button', { name: 'Speichern' }).click();
    await expect(admin.locator('#lehrkraft-email')).toHaveAccessibleDescription('Bitte ausfüllen.');
    await expect(admin.locator('#lehrkraft-kuerzel')).toHaveAccessibleDescription('Bitte ausfüllen.');
    await expect(admin.locator('#lehrkraft-email')).toBeFocused();

    await admin.locator('#lehrkraft-email').fill('mueller');
    await expect(admin.locator('#lehrkraft-email')).toHaveAccessibleDescription('Bitte eine gültige E-Mail-Adresse eingeben.');

    await admin.goto('/dashboard/einstellungen?bereich=kategorien');
    await admin.getByRole('button', { name: 'Kategorie hinzufügen' }).click();
    await admin.getByRole('dialog', { name: 'Neue Kategorie' }).getByRole('button', { name: 'Erstellen' }).click();
    await expect(admin.getByLabel('Name der Kategorie')).toHaveAccessibleDescription('Bitte ausfüllen.');
});

test('Fällt der Termin auf ein Wochenende, steht das am Datum', async ({ browser }) => {
    const seite = await person(browser, 'mueller');
    await antragsart(seite, 'Sonstiges');
    const bisSamstag = 7 + ((6 - new Date(inTagen(0)).getUTCDay() + 7) % 7);
    await seite.getByLabel('Datum').fill(inTagen(bisSamstag));
    await expect(seite.getByText('Das ist ein Samstag.')).toBeVisible();
    await seite.getByLabel('Datum').fill(inTagen(bisSamstag + 2));
    await expect(seite.getByText('Das ist ein')).toHaveCount(0);
});
