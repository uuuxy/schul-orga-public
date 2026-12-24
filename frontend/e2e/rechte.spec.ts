// Rechte je Antrag an einer Stelle (docs/ERLEDIGT.md, Schritt 8): Was Lehrkraft, Stelle und
// Schulleitung an einem Antrag dürfen, entscheidet der Server (domain.RechteAmAntrag), für die
// Schnittstelle und die Knöpfe gleich. Wer nicht beteiligt ist, erfährt nicht, dass es den Antrag
// gibt (404); wer beteiligt ist, aber nicht so, bekommt 403; was im Stand nicht geht, 409.
import { expect, test, type Page } from '@playwright/test';
import { apiPost, einmalig, inTagen, person, stelleBeteiligen } from './hilfen';

/** Ruft die Schnittstelle mit dem CSRF-Token auf und gibt nur den Status zurück. */
async function status(page: Page, methode: 'get' | 'post' | 'put' | 'patch' | 'delete', pfad: string, daten: unknown = {}): Promise<number> {
    const csrf = (await page.context().cookies()).find((c) => c.name === 'csrf_token')?.value ?? '';
    return (await page.request[methode](pfad, { data: daten, headers: { 'X-CSRF-Token': csrf } })).status();
}

test('Jede Rolle darf am Antrag nur, was zu ihr gehört, und sieht nur diese Knöpfe', async ({ browser }) => {
    const titel = einmalig('Rechte');
    const name = `hausmeister-${Date.now().toString(36)}`;
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Bitte tauschen.', category: 'Raumänderung', class: '7a',
        due_date: `${inTagen(30)}T00:00:00Z`,
        details: JSON.stringify({ is_single_hour: true, single_hour: '3', new_room_type: 'Klassenraum', new_room_name: 'B202', reason: 'Beamer defekt' }),
    });
    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', `${name}@schule.test`);
    const stelle = await person(browser, name);
    const fremde = await person(browser, 'schmidt');

    // Über die Schnittstelle, solange der Antrag in Abstimmung ist.
    expect(await status(fremde, 'post', `/api/tasks/${id}/withdraw`), 'fremde Lehrkraft zieht zurück').toBe(404);
    expect(await status(fremde, 'get', `/api/tasks/${id}/approvals`), 'fremde Lehrkraft liest Beteiligte').toBe(404);
    expect(await status(lehrkraft, 'patch', `/api/tasks/${id}/status`, { status: 'Approved' }), 'Lehrkraft entscheidet').toBe(403);
    expect(await status(lehrkraft, 'get', `/api/tasks/${id}/approvals`), 'Lehrkraft liest Adressen').toBe(403);
    expect(await status(lehrkraft, 'post', `/api/tasks/${id}/antwort`, { zustimmung: true }), 'Lehrkraft antwortet als Stelle').toBe(403);
    expect(await status(stelle, 'patch', `/api/tasks/${id}/status`, { status: 'Approved' }), 'Stelle entscheidet').toBe(403);
    expect(await status(stelle, 'post', `/api/tasks/${id}/withdraw`), 'Stelle zieht zurück').toBe(403);
    expect(await status(stelle, 'put', `/api/tasks/${id}`, { title: 'fremd' }), 'Stelle ändert den Antrag').toBe(403);
    expect(await status(fremde, 'get', `/api/tasks/${id}/formular`), 'fremde Lehrkraft lädt das Formular').toBe(404);

    // Die Schulleitung bearbeitet und beteiligt auch in Abstimmung; beides geht nur vor der
    // Entscheidung (Bearbeiten selbst: e2e/aendern.spec.ts).
    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await expect(detail.getByRole('button', { name: 'Stellen beteiligen' })).toBeVisible();
    await expect(detail.getByRole('link', { name: 'Bearbeiten' })).toBeVisible();

    await detail.getByRole('button', { name: 'Genehmigen' }).click();
    await schulleitung.getByRole('dialog').getByRole('button', { name: 'Genehmigen' }).click();
    await expect(detail.getByRole('button', { name: 'Wieder öffnen' })).toBeVisible();
    await expect(detail.getByRole('link', { name: 'Bearbeiten' })).toHaveCount(0);
    await expect(detail.getByRole('button', { name: 'Stellen beteiligen' })).toHaveCount(0);
    expect(await status(schulleitung, 'get', `/api/tasks/${id}/formular`), 'Formular nach der Entscheidung').toBe(409);
    expect(await status(schulleitung, 'delete', `/api/tasks/${id}/approvals/Hausmeister`), 'Stelle nach der Entscheidung entfernen').toBe(409);

    // Die Lehrkraft zieht Entschiedenes nicht mehr zurück, weder per Knopf noch über die Schnittstelle.
    await lehrkraft.goto('/meine-antraege');
    const karte = lehrkraft.getByRole('listitem').filter({ hasText: titel });
    await expect(karte).toContainText('Genehmigt');
    await expect(karte.getByRole('button', { name: 'Zurückziehen' })).toHaveCount(0);
    await expect(karte.getByRole('link', { name: 'Bearbeiten' })).toHaveCount(0);
    expect(await status(lehrkraft, 'post', `/api/tasks/${id}/withdraw`), 'Zurückziehen nach der Entscheidung').toBe(409);
    expect(await status(lehrkraft, 'put', `/api/tasks/${id}`, { title: 'neu' }), 'Ändern nach der Entscheidung').toBe(409);
});
