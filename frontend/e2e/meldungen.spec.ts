// Benachrichtigungen folgen dem Protokoll (docs/ERLEDIGT.md, Schritt 8): Aus jedem Ereignis im
// Verlauf gehen die Mails an die, die es angeht. Die Stellen erfahren auch vom Ändern,
// Kommentieren, Zurückziehen und Entscheiden; wer gehandelt hat, bekommt keine Mail darüber.
import { expect, test, type Page } from '@playwright/test';
import { apiPost, einmalig, inTagen, linkAusMail, mailsAn, person, stelleBeteiligen, stelleOeffnet } from './hilfen';

/** Wartet, bis eine Mail an empfaenger zum Antrag den Text enthält (Mails gehen im Hintergrund raus). */
async function mailMit(antragId: number, empfaenger: string, text: string): Promise<void> {
    await expect.poll(() => mailsAn(antragId, empfaenger), { message: `Mail an ${empfaenger}: ${text}` }).toContain(text);
}

async function antragMitStellen(browser: import('@playwright/test').Browser, titel: string) {
    const kennung = Date.now().toString(36);
    const hausmeister = `hausmeister-${kennung}@schule.test`;
    const presse = `presse-${kennung}@schule.test`;
    const lehrkraft = await person(browser, 'mueller');
    const angaben = {
        title: titel, description: 'Bitte tauschen.', category: 'Raumänderung', class: '7a',
        due_date: `${inTagen(30)}T00:00:00Z`,
        details: JSON.stringify({ is_single_hour: true, single_hour: '3', new_room_type: 'Klassenraum', new_room_name: 'B202', reason: 'Beamer defekt' }),
    };
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', angaben);
    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', hausmeister);
    await stelleBeteiligen(schulleitung, id, 'Presse', presse);
    return { id, angaben, lehrkraft, schulleitung, hausmeister, presse };
}

async function schreiben(page: Page, methode: 'put' | 'patch', pfad: string, daten: unknown): Promise<void> {
    const csrf = (await page.context().cookies()).find((c) => c.name === 'csrf_token')?.value ?? '';
    const antwort = await page.request[methode](pfad, { data: daten, headers: { 'X-CSRF-Token': csrf } });
    expect(antwort.ok(), `${pfad}: ${antwort.status()} ${await antwort.text()}`).toBe(true);
}

test('Die Stellen erfahren vom Ändern, Kommentieren und Zurückziehen, ihr Link bleibt lesbar', async ({ browser }) => {
    const titel = einmalig('Meldungen');
    const { id, angaben, lehrkraft, schulleitung, hausmeister, presse } = await antragMitStellen(browser, titel);
    await mailMit(id, 'mueller@schule.test', 'Ihr Antrag ist eingegangen.');
    const link = await linkAusMail(id, hausmeister);
    await mailMit(id, presse, 'Sie bekommen diesen Antrag zur Kenntnis.');

    // Geändert wird mit allem, was das Formular schickt (e2e/aendern.spec.ts), hier nur der Titel.
    await schreiben(schulleitung, 'put', `/api/tasks/${id}`, { ...angaben, title: `${titel} neu` });
    await mailMit(id, hausmeister, 'Die Schulleitung hat den Antrag geändert: Titel. Ihre Antwort steht noch aus.');
    await mailMit(id, presse, 'Die Schulleitung hat den Antrag geändert: Titel.');
    await mailMit(id, 'mueller@schule.test', 'Die Schulleitung hat Ihren Antrag geändert: Titel.');

    await apiPost(schulleitung, `/api/tasks/${id}/kommentare`, { text: 'Bitte den Schlüssel abholen.' });
    await mailMit(id, hausmeister, 'Bitte den Schlüssel abholen.');

    await apiPost(lehrkraft, `/api/tasks/${id}/withdraw`, {});
    await mailMit(id, hausmeister, 'Die Lehrkraft hat den Antrag zurückgezogen. Ihre Antwort ist nicht mehr nötig.');
    await mailMit(id, presse, 'Die Lehrkraft hat den Antrag zurückgezogen.');
    expect(mailsAn(id, 'mueller@schule.test'), 'keine Mail an die Lehrkraft über ihr eigenes Zurückziehen').not.toContain('zurückgezogen');

    // Der Link aus der Anfrage gilt weiter und zeigt, wie es ausging.
    const seite = await stelleOeffnet(browser, link);
    await expect(seite.getByRole('region', { name: 'Ihre Antwort' })).toContainText('Die Lehrkraft hat den Antrag zurückgezogen.');
});

test('Entscheiden und Wiederöffnen erfahren Lehrkraft und Stellen', async ({ browser }) => {
    const titel = einmalig('Entscheidung');
    const { id, schulleitung, hausmeister, presse } = await antragMitStellen(browser, titel);
    await linkAusMail(id, hausmeister);

    await schreiben(schulleitung, 'patch', `/api/tasks/${id}/status`, { status: 'Approved', reason: 'Raum ist frei.' });
    await mailMit(id, 'mueller@schule.test', 'Die Schulleitung hat Ihren Antrag genehmigt.');
    await mailMit(id, hausmeister, 'Die Schulleitung hat den Antrag genehmigt.');
    await mailMit(id, presse, 'Raum ist frei.');

    // Der Knopf in der Mail führt zu diesem Antrag, nicht nur zur Liste.
    await mailMit(id, 'mueller@schule.test', `/meine-antraege?antrag=${id}`);
    const lehrkraft = await person(browser, 'mueller');
    await lehrkraft.goto(`/meine-antraege?antrag=${id}`);
    await expect(lehrkraft.getByRole('listitem').filter({ hasText: titel })).toHaveAttribute('aria-current', 'true');

    await schreiben(schulleitung, 'patch', `/api/tasks/${id}/status`, { bisher: 'Approved', status: 'Open' });
    await mailMit(id, 'mueller@schule.test', 'Die Schulleitung hat Ihren Antrag wieder geöffnet, er wird neu entschieden.');
    await mailMit(id, hausmeister, 'Bis dahin können Sie Ihre Antwort geben oder ändern.');
});

test('Meine Anträge und Meine Freigaben aktualisieren sich ohne Neuladen', async ({ browser }) => {
    const titel = einmalig('Live');
    const name = `hausmeister-${Date.now().toString(36)}`;
    const lehrkraft = await person(browser, 'mueller');
    await lehrkraft.goto('/meine-antraege');
    const stelle = await person(browser, name);
    await stelle.goto('/meine-freigaben');
    await expect(stelle.getByText('Sie sind an keinem Antrag beteiligt.')).toBeVisible();

    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Bitte tauschen.', category: 'Raumänderung', class: '7a',
        due_date: `${inTagen(30)}T00:00:00Z`,
        details: JSON.stringify({ is_single_hour: true, single_hour: '3', new_room_type: 'Klassenraum', new_room_name: 'B202', reason: 'Beamer defekt' }),
    });
    const karte = lehrkraft.getByRole('listitem').filter({ hasText: titel });
    await expect(karte, 'der neue Antrag erscheint ohne Neuladen').toBeVisible();

    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', `${name}@schule.test`);
    await expect(stelle.getByRole('listitem', { name: titel }), 'die Anfrage erscheint bei der Stelle').toContainText('Zustimmen');

    await schreiben(schulleitung, 'patch', `/api/tasks/${id}/status`, { status: 'Approved' });
    await expect(karte, 'die Entscheidung erscheint bei der Lehrkraft').toContainText('Genehmigt');
    await expect(stelle.getByRole('listitem', { name: titel })).toContainText('Ihre Antwort ist nicht mehr nötig.');
});
