// Kommentar und interne Notiz getrennt (docs/ERLEDIGT.md, Schritt 8): Kommentare lesen und schreiben
// alle Beteiligten im Verlauf. Die interne Notiz sieht nur die Schulleitung, auch die Anfrage-Mail
// an eine Stelle schickt sie nicht mehr mit.
import { expect, test } from '@playwright/test';
import { apiPost, einmalig, inTagen, linkAusMail, mailsAn, person, stelleBeteiligen, stelleOeffnet } from './hilfen';

test('Kommentare lesen alle Beteiligten, interne Notizen nur die Schulleitung', async ({ browser }) => {
    const titel = einmalig('Theaterbesuch');
    const notiz = 'Busunternehmen noch anrufen.';
    const kommentar = /Schulleitung – Kommentar: Bitte den Bus für 8 Uhr bestellen\./;
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Theaterbesuch im Stadttheater.', category: 'Tagesexkursion', class: '8a',
        due_date: `${inTagen(30)}T00:00:00Z`, schedule_matched: true, compliance_verified: true,
       
    });

    // Die Schulleitung schreibt eine interne Notiz und einen Kommentar.
    const schulleitung = await person(browser, 'admin');
    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await detail.getByRole('textbox', { name: 'Interne Notizen' }).fill(notiz);
    await expect(detail.getByText('Gespeichert')).toBeVisible();
    const feld = detail.getByRole('textbox', { name: 'Kommentar für alle Beteiligten' });
    await feld.fill('Bitte den Bus für 8 Uhr bestellen.');
    await detail.getByRole('button', { name: 'Kommentieren' }).click();
    await expect(detail.getByRole('region', { name: 'Verlauf' }).getByRole('listitem').filter({ hasText: kommentar })).toHaveCount(1);
    await expect(feld).toHaveValue('');

    // Die Technik wird danach angefragt. Vorher stand die Notiz in ihrer Mail.
    await stelleBeteiligen(schulleitung, id, 'Technik', 'technik@schule.test');
    const technik = await stelleOeffnet(browser, await linkAusMail(id, 'technik@schule.test'));
    const mail = mailsAn(id, 'technik@schule.test');
    expect(mail).toContain(titel);
    expect(mail).not.toContain(notiz);

    // Die Technik über ihren Link und die Lehrkraft lesen den Kommentar, die Notiz nicht.
    await expect(technik.getByRole('region', { name: 'Verlauf' })).toContainText(kommentar);
    await expect(technik.locator('body')).not.toContainText(notiz);
    await lehrkraft.goto('/meine-antraege');
    const antrag = lehrkraft.getByRole('listitem').filter({ hasText: titel });
    await expect(antrag).toContainText(kommentar);
    await expect(lehrkraft.locator('body')).not.toContainText(notiz);

    // Die Technik fragt über ihren Link nach, die Lehrkraft antwortet; beides erscheint bei allen.
    await technik.getByRole('button', { name: 'Kommentar schreiben' }).click();
    await technik.getByRole('textbox', { name: 'Kommentar für alle Beteiligten' }).fill('Brauchen Sie einen Beamer?');
    await technik.getByRole('button', { name: 'Kommentieren' }).click();
    await expect(technik.getByRole('region', { name: 'Verlauf' })).toContainText('Technik – Kommentar: Brauchen Sie einen Beamer?');
    await expect.poll(() => mailsAn(id, 'mueller@schule.test')).toContain('Neuer Kommentar von der Stelle „Technik“:');
    expect(mailsAn(id, 'technik@schule.test')).not.toContain('Brauchen Sie einen Beamer?');

    await expect(antrag, 'ohne Neuladen').toContainText('Technik – Kommentar: Brauchen Sie einen Beamer?');
    await antrag.getByRole('button', { name: 'Kommentar schreiben' }).click();
    await antrag.getByRole('textbox', { name: 'Kommentar für alle Beteiligten' }).fill('Nein, danke.');
    await antrag.getByRole('button', { name: 'Kommentieren' }).click();
    await expect(antrag).toContainText('Lehrkraft – Kommentar: Nein, danke.');

    // Die Schulleitung sieht im Eingang, dass jemand geschrieben hat, bis sie reagiert.
    await schulleitung.goto(`/dashboard?antrag=${id}`);
    const zeile = schulleitung.getByRole('link').filter({ hasText: titel });
    await expect(zeile).toContainText('Neuer Kommentar: Lehrkraft');
    await feld.fill('Dann ist alles klar.');
    await detail.getByRole('button', { name: 'Kommentieren' }).click();
    await expect(zeile).not.toContainText('Neuer Kommentar');
});
