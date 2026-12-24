// Regeln je Kategorie (docs/ERLEDIGT.md, Schritt 8): Welche Stellen ein Antrag von Anfang an
// braucht, stellt die Schulleitung je Kategorie ein; beim Einreichen werden sie angefragt, wer
// den Antrag zur Kenntnis bekommt, muss nicht zustimmen.
import { expect, test } from '@playwright/test';
import { apiPost, einmalig, inTagen, linkAusMail, person, snackbar } from './hilfen';

test('Die Stellen einer Kategorie werden beim Einreichen beteiligt', async ({ browser }) => {
    const kategorie = einmalig('Konzert');
    const kennung = Date.now().toString(36);
    const hausmeister = `hausmeister-${kennung}@schule.test`;
    const presse = `presse-${kennung}@schule.test`;
    const admin = await person(browser, 'admin');
    await apiPost(admin, '/api/admin/departments', { id: 'role_hausmeister', name: 'Hausmeister', manager_email: hausmeister, description: 'Gebäudemanagement' });
    await apiPost(admin, '/api/admin/departments', { id: 'role_presse', name: 'Presse / Öffentlichkeit', manager_email: presse, description: 'Pressemitteilungen', zur_kenntnis: true });

    await admin.goto('/dashboard/einstellungen?bereich=kategorien');
    await admin.getByRole('button', { name: 'Kategorie hinzufügen' }).click();
    const neu = admin.getByRole('dialog', { name: 'Neue Kategorie' });
    await neu.getByLabel('Name der Kategorie').fill(kategorie);
    await neu.getByRole('button', { name: 'Hausmeister', exact: true }).click();
    await neu.getByRole('button', { name: 'Presse / Öffentlichkeit (zur Kenntnis)' }).click();
    await expect(neu.getByRole('button', { name: 'Hausmeister', exact: true })).toHaveAttribute('aria-pressed', 'true');
    await neu.getByRole('button', { name: 'Erstellen' }).click();
    await expect(snackbar(admin)).toContainText(`Kategorie „${kategorie}“ angelegt`);
    const zeile = admin.getByRole('button', { name: `${kategorie} bearbeiten` });
    await expect(zeile).toContainText('Von Anfang an: Hausmeister, Presse / Öffentlichkeit');

    const lehrkraft = await person(browser, 'mueller');
    const einreichen = async () =>
        (await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
            title: einmalig('Schulkonzert'), description: 'In der Aula.', category: kategorie, class: '7a',
            due_date: `${inTagen(30)}T00:00:00Z`,
        })).id;
    const id = await einreichen();
    const beteiligte: { role: string; email: string; status: string }[] = await (await admin.request.get(`/api/tasks/${id}/approvals`)).json();
    expect(beteiligte.map((b) => `${b.role} ${b.email} ${b.status}`).sort()).toEqual([
        `Hausmeister ${hausmeister} PendingApproval`,
        `Presse / Öffentlichkeit ${presse} Notified`,
    ]);
    await linkAusMail(id, hausmeister);

    // Ohne Stellen braucht die Kategorie niemanden mehr.
    await zeile.click();
    const dialog = admin.getByRole('dialog', { name: 'Kategorie bearbeiten' });
    await dialog.getByRole('button', { name: 'Hausmeister', exact: true }).click();
    await dialog.getByRole('button', { name: 'Presse / Öffentlichkeit (zur Kenntnis)' }).click();
    await dialog.getByRole('button', { name: 'Speichern' }).click();
    await expect(snackbar(admin)).toContainText(`Kategorie „${kategorie}“ gespeichert`);
    const ohne = await einreichen();
    expect(await (await admin.request.get(`/api/tasks/${ohne}/approvals`)).json()).toEqual([]);
});
