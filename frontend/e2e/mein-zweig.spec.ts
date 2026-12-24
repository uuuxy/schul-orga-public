// „Mein Zweig“ (docs/OFFEN.md, Entscheidung vom 24.12.2026): Die Zweigleitung und ihre Vertretung sehen
// die Schultermine ihres Zweigs mit dem eigenen Schulkonto. Vorher gab es dafür eine Seite mit einem
// gemeinsamen Kennwort je Zweig.
import { expect, test, type Page } from '@playwright/test';
import { apiPost, einmalig, inTagen, person } from './hilfen';

/** Wer das Gymnasium leitet und vertritt, wie unter Einstellungen → Abteilungen. */
async function gymnasiumLeiten(schulleitung: Page, leitung: string, vertretung: string): Promise<void> {
    await apiPost(schulleitung, '/api/admin/departments', {
        id: 'gymnasium', name: 'Gymnasium', description: 'Klassen 7-10 G', manager_email: leitung, vertretung_email: vertretung,
    });
}

async function termin(lehrkraft: Page, titel: string, klasse: string, tage: number): Promise<number> {
    const tag = inTagen(tage);
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: '', category: 'Veranstaltung', class: klasse, due_date: `${tag}T00:00:00Z`,
        details: JSON.stringify({ companions: 'WEB' }),
    });
    return id;
}

test('Zweigleitung und Vertretung sehen die Termine ihres Zweigs mit dem eigenen Konto', async ({ browser }) => {
    const schulleitung = await person(browser, 'admin');
    const lehrkraft = await person(browser, 'mueller');
    const [gym, gemischt, unterstufe, schule, abgelehnt] = ['Museum 7G1', 'Wandertag 5a und 8G2', 'Zoo 5a', 'Schulfest', 'Kino 9G1'].map(einmalig);
    const genehmigt = await termin(lehrkraft, gym, '7G1', 20);
    await termin(lehrkraft, gemischt, '5a, 8G2', 21);
    await termin(lehrkraft, unterstufe, '5a', 22);
    await termin(lehrkraft, schule, 'Schulveranstaltung', 23); // so schickt es das Formular ohne Klasse
    const nein = await termin(lehrkraft, abgelehnt, '9G1', 24);
    await apiPost(schulleitung, `/api/tasks/${genehmigt}/status`, { status: 'Approved' }, 'PATCH');
    await apiPost(schulleitung, `/api/tasks/${nein}/status`, { status: 'Rejected', reason: 'Klausurwoche' }, 'PATCH');

    await gymnasiumLeiten(schulleitung, 'zweigleitung@schule.test', 'vertretung@schule.test');
    try {
        for (const name of ['zweigleitung', 'vertretung']) {
            const seite = await person(browser, name);
            await seite.getByRole('navigation', { name: 'Hauptnavigation' }).getByRole('link', { name: 'Mein Zweig' }).click();
            await expect(seite.getByRole('heading', { name: 'Mein Zweig' })).toBeVisible();
            await expect(seite.getByText('Schultermine für Gymnasium')).toBeVisible();
            const zeile = (titel: string) => seite.getByRole('listitem').filter({ hasText: titel });
            await expect(zeile(gym)).toContainText('7G1 · Veranstaltung');
            await expect(zeile(gym)).toContainText('Begleitung: WEB');
            await expect(zeile(gym)).not.toContainText('noch nicht entschieden');
            await expect(zeile(gemischt)).toContainText('noch nicht entschieden');
            await expect(zeile(schule)).toContainText('ganze Schule');
            await expect(zeile(unterstufe)).toHaveCount(0);
            await expect(zeile(abgelehnt)).toHaveCount(0);
            // Ein Zweig: Es gibt nichts auszuwählen.
            await expect(seite.getByRole('group', { name: 'Zweig' })).toHaveCount(0);

            await seite.getByLabel('Bis').fill(inTagen(20));
            await expect(zeile(gemischt)).toHaveCount(0);
            await expect(zeile(gym)).toBeVisible();
        }

        // Die Schulleitung sieht alle Zweige und wählt.
        await schulleitung.goto('/dashboard/kalender/zweige');
        await expect(schulleitung.getByText(unterstufe)).toBeVisible();
        await schulleitung.getByRole('group', { name: 'Zweig' }).getByRole('button', { name: 'Gymnasium' }).click();
        await expect(schulleitung.getByText(unterstufe)).toHaveCount(0);
        await expect(schulleitung.getByText(gemischt)).toBeVisible();
        await expect(schulleitung.getByText(schule)).toBeVisible();
    } finally {
        await gymnasiumLeiten(schulleitung, '', '');
    }

    // Wer keinen Zweig leitet, hat den Eintrag nicht und bekommt vom Server nichts.
    await lehrkraft.goto('/mein-zweig');
    await expect(lehrkraft.getByText('Sie sind bei keinem Zweig als Zweigleitung eingetragen')).toBeVisible();
    await lehrkraft.goto('/');
    await expect(lehrkraft.getByRole('link', { name: 'Meine Anträge' })).toBeVisible();
    await expect(lehrkraft.getByRole('link', { name: 'Mein Zweig' })).toHaveCount(0);
    expect(await (await lehrkraft.request.get(`/api/zweigtermine?von=${inTagen(0)}`)).json()).toEqual({ zweige: [], termine: [] });
});

test('Ohne Anmeldung gibt es keine Termine, auch nicht mit dem alten Kennwort', async ({ page, request }) => {
    expect((await request.get(`/api/zweigtermine?von=${inTagen(0)}`)).status()).toBe(401);
    expect((await request.post('/api/tasks/branch-login', { data: { token: 'gymnasium' } })).ok()).toBe(false);
    await page.goto('/mein-zweig');
    await page.waitForURL(/\/login\?redirect=%2Fmein-zweig/);
});
