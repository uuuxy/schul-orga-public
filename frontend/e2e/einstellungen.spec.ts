// Einstellungen wie in den Google-Apps (docs/ERLEDIGT.md, Schritt 9): Listen statt Karten in Karten,
// Rollen & Rechte als Personenliste mit der Rolle als Menü, Hinzufügen und Bearbeiten in Dialogen;
// dazu der Konflikt bei doppeltem Namen (409) und das Layout „Liste und Detail“ auf dem Handy.
import { expect, test, type Page } from '@playwright/test';
import { apiPost, einmalig, inTagen, kollegium, person, snackbar } from './hilfen';

test('Kategorie anlegen, doppelt anlegen, über den Dialog löschen', async ({ browser }) => {
    const name = einmalig('Exkursion');
    const admin = await person(browser, 'admin');
    await admin.goto('/dashboard/einstellungen?bereich=kategorien');
    const neu = admin.getByRole('dialog', { name: 'Neue Kategorie' });

    await admin.getByRole('button', { name: 'Kategorie hinzufügen' }).click();
    await neu.getByLabel('Name der Kategorie').fill(name);
    await neu.getByRole('button', { name: 'Erstellen' }).click();
    await expect(snackbar(admin)).toContainText(`Kategorie „${name}“ angelegt`);
    await expect(neu).toHaveCount(0);

    // Der Name ist vergeben: Der Dialog bleibt offen, nichts geht verloren.
    await admin.getByRole('button', { name: 'Kategorie hinzufügen' }).click();
    await neu.getByLabel('Name der Kategorie').fill(name);
    await neu.getByRole('button', { name: 'Erstellen' }).click();
    // Die Meldung steht im Dialog: Dahinter läge sie im Dunkeln, und ein Screenreader schwiege.
    await expect(neu.getByRole('alert')).toContainText(`Eine Kategorie „${name}“ gibt es schon.`);
    await expect(neu.getByLabel('Name der Kategorie')).toHaveValue(name);
    await neu.getByRole('button', { name: 'Abbrechen' }).click();

    const bearbeiten = admin.getByRole('dialog', { name: 'Kategorie bearbeiten' });
    const frage = admin.getByRole('dialog', { name: `Kategorie „${name}“ löschen?` });
    await admin.getByRole('button', { name: `${name} bearbeiten` }).click();
    await bearbeiten.getByRole('button', { name: 'Löschen' }).click();
    await expect(frage).toBeVisible();
    await admin.keyboard.press('Escape');
    await expect(frage).toHaveCount(0);

    // Nein gesagt: Man ist wieder beim Bearbeiten.
    await bearbeiten.getByRole('button', { name: 'Löschen' }).click();
    await frage.getByRole('button', { name: 'Löschen' }).click();
    await expect(snackbar(admin)).toContainText(`Kategorie „${name}“ gelöscht.`);
    await expect(admin.getByText(name, { exact: true })).toHaveCount(0);
});

test('Auf dem Handy erst die Liste, dann der Bereich mit Zurück-Pfeil', async ({ browser }) => {
    const admin = await person(browser, 'admin', { width: 390, height: 844 });
    await admin.goto('/dashboard/einstellungen');

    const liste = admin.getByRole('navigation', { name: 'Bereiche der Einstellungen' });
    await expect(liste).toBeVisible();
    const breite = await admin.evaluate(() => document.documentElement.scrollWidth);
    expect(breite, 'Die Seite darf nicht seitlich überlaufen').toBeLessThanOrEqual(390);

    await liste.getByRole('button', { name: 'Kategorien' }).click();
    await expect(admin).toHaveURL(/bereich=kategorien/);
    await expect(admin.getByRole('heading', { name: 'Kategorien', level: 1 })).toBeVisible();
    await expect(liste).toBeHidden();

    await admin.getByRole('button', { name: 'Zurück zu den Einstellungen' }).click();
    await expect(liste).toBeVisible();
});

test('Rollen & Rechte: Person hinzufügen, Rolle im Menü ändern, Rechte entfernen', async ({ browser }) => {
    const adresse = `sekretariat-${Date.now().toString(36)}@schule.test`;
    const admin = await person(browser, 'admin');
    await admin.goto('/dashboard/einstellungen?bereich=rollen');

    // Die eigene Rolle steht ohne Menü da: Niemand nimmt sich selbst die Administration.
    const ich = admin.getByRole('listitem').filter({ hasText: 'admin@schule.test' });
    await expect(ich).toContainText('Sie');
    await expect(ich).toContainText('Administrator');
    await expect(ich.getByRole('button')).toHaveCount(0);

    await admin.getByRole('button', { name: 'Person hinzufügen' }).click();
    const dialog = admin.getByRole('dialog', { name: 'Person hinzufügen' });
    await expect(dialog.getByRole('button', { name: 'Mitarbeiter' })).toHaveAttribute('aria-pressed', 'true');
    await dialog.getByLabel('E-Mail-Adresse').fill(adresse);
    await dialog.getByRole('button', { name: 'Hinzufügen' }).click();
    await expect(snackbar(admin)).toContainText(`${adresse} ist jetzt Mitarbeiter.`);
    await expect(dialog).toHaveCount(0);

    // Das Menü öffnet auf der gewählten Rolle, die Pfeiltasten wandern, Enter wählt. Die Rollen
    // stehen wie in Google Drive von wenig zu viel Rechten.
    const menue = admin.getByRole('menu', { name: `Rolle von ${adresse}` });
    await admin.getByRole('button', { name: `Rolle von ${adresse} ändern` }).click();
    await expect(menue.getByRole('menuitemradio', { name: 'Mitarbeiter' })).toHaveAttribute('aria-checked', 'true');
    await expect(menue.getByRole('menuitemradio', { name: 'Mitarbeiter' })).toBeFocused();
    await admin.keyboard.press('ArrowUp');
    await expect(menue.getByRole('menuitem', { name: 'Rechte entfernen' })).toBeFocused();
    await admin.keyboard.press('ArrowDown');
    await admin.keyboard.press('ArrowDown');
    await expect(menue.getByRole('menuitemradio', { name: 'Administrator' })).toBeFocused();
    await admin.keyboard.press('Enter');
    await expect(snackbar(admin)).toContainText(`${adresse} ist jetzt Administrator.`);
    await expect(menue).toBeHidden();

    // Escape schließt, der Fokus kehrt zum Auslöser zurück.
    const rolle = admin.getByRole('button', { name: `Rolle von ${adresse} ändern` });
    await rolle.click();
    await expect(menue).toBeVisible();
    await admin.keyboard.press('Escape');
    await expect(menue).toBeHidden();
    await expect(rolle).toBeFocused();

    await rolle.click();
    await menue.getByRole('menuitem', { name: 'Rechte entfernen' }).click();
    await admin.getByRole('dialog', { name: `Rechte für ${adresse} entfernen?` }).getByRole('button', { name: 'Entfernen' }).click();
    await expect(snackbar(admin)).toContainText(`${adresse} hat keine Sonderrechte mehr.`);
    await expect(admin.getByText(adresse, { exact: true })).toHaveCount(0);
    const rollen = await (await admin.request.get('/api/admin/roles')).json();
    expect(rollen[adresse]).toBe('teacher');
});

test('Lehrkräfte: hinzufügen, suchen, umbenennen, entfernen; ein Kürzel gibt es nur einmal', async ({ browser }) => {
    const kennung = Date.now().toString(36);
    const adresse = `lehrkraft-${kennung}@schule.test`;
    const kuerzel = `Z${kennung.slice(-4)}`.toUpperCase();
    const admin = await person(browser, 'admin');
    await admin.goto('/dashboard/einstellungen?bereich=lehrer');
    const neu = admin.getByRole('dialog', { name: 'Lehrkraft hinzufügen' });
    const hinzufuegen = async (email: string) => {
        await admin.getByRole('button', { name: 'Lehrkraft hinzufügen' }).click();
        await neu.getByLabel('E-Mail-Adresse').fill(email);
        await neu.getByLabel('Kürzel').fill(kuerzel.toLowerCase());
        await neu.getByLabel('Nachname').fill('Beispiel');
        await neu.getByRole('button', { name: 'Speichern' }).click();
    };
    await hinzufuegen(adresse);
    await expect(snackbar(admin)).toContainText(`${kuerzel} gespeichert.`);
    await expect(neu).toHaveCount(0);

    await hinzufuegen(`andere-${kennung}@schule.test`);
    await expect(neu.getByRole('alert')).toContainText(`Das Kürzel ${kuerzel} hat schon eine andere Lehrkraft.`);
    await neu.getByRole('button', { name: 'Abbrechen' }).click();

    await admin.getByRole('searchbox', { name: 'Lehrkraft suchen' }).fill(kuerzel);
    const kollegen = admin.getByRole('region', { name: 'Kollegium' }).getByRole('listitem');
    await expect(kollegen).toHaveCount(1);
    await expect(kollegen).toContainText(adresse);
    await kollegen.getByRole('button', { name: `${kuerzel}, Beispiel bearbeiten` }).click();
    const bearbeiten = admin.getByRole('dialog', { name: 'Lehrkraft bearbeiten' });
    await bearbeiten.getByLabel('Vorname').fill('Berta');
    await bearbeiten.getByRole('button', { name: 'Speichern' }).click();
    await expect(kollegen).toContainText('Berta Beispiel');

    await kollegen.getByRole('button').click();
    await bearbeiten.getByRole('button', { name: 'Entfernen' }).click();
    await admin.getByRole('dialog', { name: `${kuerzel}, Berta Beispiel entfernen?` }).getByRole('button', { name: 'Entfernen' }).click();
    await expect(snackbar(admin)).toContainText(`${kuerzel} entfernt.`);
    await expect(kollegen.filter({ hasText: adresse })).toHaveCount(0);
});

// Eine neue Adresse, etwa nach einer Heirat, machte früher eine neue Person: ohne Anträge, ohne Planung.
test('Neue Adresse einer Lehrkraft: Ihre Anträge kommen mit', async ({ browser }) => {
    const kennung = Date.now().toString(36);
    const kuerzel = `Y${kennung.slice(-4)}`.toUpperCase();
    const [alt, neu] = [`ledig-${kennung}`, `verheiratet-${kennung}`];
    const admin = await person(browser, 'admin');
    await apiPost(admin, '/api/admin/teachers', { email: `${alt}@schule.test`, kuerzel, vorname: '', nachname: '' });
    const titel = einmalig('Lesung');
    const lehrkraft = await person(browser, alt);
    await apiPost(lehrkraft, '/api/tasks', { title: titel, description: 'In der Bücherei.', category: 'Sonstiges', class: '7a', due_date: `${inTagen(30)}T00:00:00Z` });

    await admin.goto('/dashboard/einstellungen?bereich=lehrer');
    await admin.getByRole('button', { name: `${kuerzel} bearbeiten` }).click();
    const dialog = admin.getByRole('dialog', { name: 'Lehrkraft bearbeiten' });
    await expect(dialog).not.toContainText('kommen mit');
    await dialog.getByLabel('E-Mail-Adresse').fill('admin@schule');
    await expect(dialog).toContainText('Anträge und Planung kommen mit.');
    await dialog.getByLabel('E-Mail-Adresse').fill(`${neu}@schule.test`);
    await dialog.getByRole('button', { name: 'Speichern' }).click();
    await expect(snackbar(admin)).toContainText(`${kuerzel} gespeichert.`);
    await expect(admin.getByRole('button', { name: `${kuerzel} bearbeiten` })).toContainText(`${neu}@schule.test`);

    // Wer noch angemeldet ist, bleibt es; angemeldet mit der neuen Adresse steht derselbe Antrag da.
    for (const page of [lehrkraft, await person(browser, neu)]) {
        await page.goto('/meine-antraege');
        await expect(page.getByRole('listitem').filter({ hasText: titel })).toBeVisible();
    }
});

test('Lehrkräfte importieren: erst die Vorschau, dann übernehmen', async ({ browser }) => {
    // Die Liste ersetzt das Kollegium, deshalb enthält sie alle, die schon da sind.
    const kennung = Date.now().toString(36);
    await kollegium(browser, 'mueller');
    const admin = await person(browser, 'admin');
    const vorhanden = (await (await admin.request.get('/api/admin/teachers')).json()) as { kuerzel: string; vorname: string; nachname: string; email: string }[];
    const zeilen = [
        ...vorhanden.filter((l) => l.email).map((l) => [l.kuerzel, l.vorname, l.nachname, l.email].join(',')),
        `I${kennung.slice(-4)},Ina,Import,import-${kennung}@schule.test`,
    ];
    await admin.goto('/dashboard/einstellungen?bereich=lehrer');
    await admin.getByRole('button', { name: 'Importieren' }).click();
    const dialog = admin.getByRole('dialog', { name: 'Lehrkräfte importieren' });
    await expect(dialog.getByRole('button', { name: 'Vorschau' })).toBeDisabled();
    await dialog.getByLabel('Liste der Lehrkräfte').setInputFiles({
        name: 'kollegium.csv',
        mimeType: 'text/csv',
        buffer: Buffer.from(['Kürzel,Vorname,Nachname,Email', ...zeilen].join('\n')),
    });
    await expect(dialog).toContainText('kollegium.csv');
    await dialog.getByRole('button', { name: 'Vorschau' }).click();
    await expect(dialog).toContainText('1 neu · 0 geändert · 0 entfernt');
    await expect(dialog.getByRole('region', { name: 'Kommen dazu' })).toContainText('Ina Import');
    await dialog.getByRole('button', { name: 'Zurück' }).click();
    await expect(dialog.getByRole('button', { name: 'Datei auswählen' })).toBeVisible();
    await dialog.getByRole('button', { name: 'Vorschau' }).click();
    await dialog.getByRole('button', { name: 'Übernehmen' }).click();
    await expect(dialog).toHaveCount(0);
    await expect(snackbar(admin)).toContainText('Kollegium übernommen: 1 neu');
    await expect(admin.getByRole('region', { name: 'Kollegium' })).toContainText(`import-${kennung}@schule.test`);
});

/** Was in einer Zeile einer Liste über ihren Rand ragt oder abgeschnitten ist. */
async function abgeschnitten(seite: Page): Promise<string[]> {
    return seite.locator('section li').evaluateAll((zeilen) =>
        zeilen.flatMap((zeile) => {
            const rand = zeile.getBoundingClientRect();
            return [...zeile.querySelectorAll('*')].flatMap((el) => {
                const r = el.getBoundingClientRect();
                if (r.width <= 1) return []; // nur für Screenreader (sr-only) oder nicht zu sehen
                const wo = `${zeile.textContent?.trim().slice(0, 40)} → ${el.tagName.toLowerCase()}`;
                if (r.left < rand.left - 0.5 || r.right > rand.right + 0.5) return [`ragt hinaus: ${wo}`];
                if (el.scrollWidth > el.clientWidth + 1 && getComputedStyle(el).overflowX !== 'visible') return [`abgeschnitten: ${wo}`];
                return [];
            });
        }),
    );
}

test('Lange Adressen brechen um, nichts ragt aus seiner Zeile', async ({ browser }) => {
    // Befund vom 14.11.2026: Rollen & Rechte schnitt Adresse und Rolle ab („admin…“, „Rol…“), in den
    // Abteilungen lief ein Name über den Kartenrand.
    const lang = `vorname.mit.langem.doppelnamen-${Date.now().toString(36)}@gymnasium-musterstadt.example`;
    const admin = await person(browser, 'admin');
    await apiPost(admin, '/api/admin/roles', { email: lang, role: 'staff' });
    await apiPost(admin, '/api/admin/teachers', { email: lang, kuerzel: `L${lang.length}`, vorname: 'Vorname', nachname: 'Mit-Langem-Doppelnamen' });
    for (const breite of [390, 900, 1400]) {
        await admin.setViewportSize({ width: breite, height: 900 });
        for (const bereich of ['lehrer', 'rollen', 'abteilungen', 'kategorien']) {
            await admin.goto(`/dashboard/einstellungen?bereich=${bereich}`);
            await expect(admin.locator('section li').first()).toBeVisible();
            expect(await abgeschnitten(admin), `${bereich} bei ${breite} Pixeln`).toEqual([]);
        }
    }
});
