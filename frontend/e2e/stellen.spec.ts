// Stellen mit Person und Vertretung (docs/ERLEDIGT.md, Schritt 8): Die Schulleitung pflegt sie unter
// Einstellungen → Abteilungen und beteiligt sie im Antrag über „Stellen beteiligen“, ohne Adressen
// einzutippen. Person und Vertretung bekommen denselben Link, beide können antworten.
import { expect, test } from '@playwright/test';
import { apiPost, einmalig, inTagen, linkAusMail, mailsAn, mailserverLehntAb, person, snackbar, stelleAntwortet, stelleBeteiligen, stelleOeffnet } from './hilfen';

test('Person und Vertretung einer Stelle: pflegen, beteiligen, antworten, entfernen', async ({ browser }) => {
    const kennung = Date.now().toString(36);
    const hausmeister = `hm-${kennung}@schule.test`;
    const vertretung = `hm-vertretung-${kennung}`;
    const admin = await person(browser, 'admin');
    await admin.goto('/dashboard/einstellungen?bereich=abteilungen');
    await admin.getByRole('button', { name: 'Hausmeister bearbeiten' }).click();
    const bearbeiten = admin.getByRole('dialog', { name: 'Hausmeister' });
    await bearbeiten.getByLabel('Person (E-Mail)').fill(hausmeister);
    await bearbeiten.getByLabel('Vertretung (E-Mail)').fill(`${vertretung}@schule.test`);
    await bearbeiten.getByRole('button', { name: 'Speichern' }).click();
    await expect(snackbar(admin)).toContainText('Hausmeister gespeichert.');
    await expect(admin.getByRole('button', { name: 'Hausmeister bearbeiten' })).toContainText(`Vertretung ${vertretung}@schule.test`);

    const titel = einmalig('Hoffest');
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Auf dem Schulhof.', category: 'Sonstiges', class: '7a',
        due_date: `${inTagen(30)}T00:00:00Z`,
    });
    await admin.goto(`/dashboard?reiter=alle&antrag=${id}`);
    // Laden die Stellen nicht, sagt es der Dialog und versucht es auf Wunsch noch einmal.
    await admin.route('**/api/stellen', (route) => route.abort(), { times: 1 });
    await admin.getByRole('region', { name: 'Gewählter Antrag' }).getByRole('button', { name: 'Stellen beteiligen' }).click();
    const dialog = admin.getByRole('dialog', { name: 'Stellen beteiligen' });
    await expect(dialog.getByRole('alert')).toContainText('Keine Verbindung zum Server.');
    await dialog.getByRole('button', { name: 'Erneut versuchen' }).click();
    await dialog.getByRole('button', { name: 'Hausmeister anfragen' }).click();
    await expect(snackbar(admin)).toContainText('Hausmeister ist beteiligt.');
    await expect(dialog.getByRole('listitem').filter({ hasText: 'Hausmeister' })).toContainText(`angefragt, Antwort steht aus · ${hausmeister} · Vertretung ${vertretung}@schule.test`);

    // Beide bekommen die Anfrage mit demselben Link.
    const link = (an: string) => mailsAn(id, an).match(/\/approval\/[A-Za-z0-9_-]+/)?.[0] ?? '';
    await expect.poll(() => link(hausmeister), { message: 'Anfrage an die Person' }).not.toBe('');
    expect(link(`${vertretung}@schule.test`)).toBe(link(hausmeister));

    // Die Vertretung antwortet angemeldet unter „Meine Freigaben“.
    const stellvertretung = await person(browser, vertretung);
    await stellvertretung.goto('/meine-freigaben');
    await stelleAntwortet(stellvertretung.getByRole('listitem', { name: titel }), 'Zustimmen');
    // Der offene Dialog zeigt die Antwort ohne Neuladen.
    await expect(dialog.getByRole('listitem').filter({ hasText: 'Hausmeister' })).toContainText('hat zugestimmt');

    // Entfernen fragt nach und nimmt die Stelle heraus.
    await dialog.getByRole('button', { name: 'Hausmeister entfernen' }).click();
    await admin.getByRole('dialog', { name: '„Hausmeister“ entfernen?' }).getByRole('button', { name: 'Entfernen' }).click();
    await expect(snackbar(admin)).toContainText('Hausmeister ist nicht mehr beteiligt.');
    await expect(dialog.getByRole('button', { name: 'Hausmeister anfragen' })).toBeVisible();

    // Auch eine Stelle mit Schrägstrich im Namen: Bis zum 24.12.2026 blieb sie trotz der Meldung stehen.
    await stelleBeteiligen(admin, id, 'Presse', `presse-${kennung}@schule.test`);
    await dialog.getByRole('button', { name: 'Presse / Öffentlichkeit entfernen' }).click();
    await admin.getByRole('dialog', { name: '„Presse / Öffentlichkeit“ entfernen?' }).getByRole('button', { name: 'Entfernen' }).click();
    await expect(dialog.getByRole('button', { name: 'Presse / Öffentlichkeit informieren' })).toBeVisible();
});

// Ein Tippfehler in der Adresse ließ den Antrag sonst still warten: Die Anfrage kam nie an, und niemand
// sah es.
test('Falsche Adresse: Der Antrag sagt es, nach der Korrektur geht die Anfrage neu hinaus', async ({ browser }) => {
    const kennung = Date.now().toString(36);
    const [falsch, richtig] = [`technk-${kennung}@schule.test`, `technik-${kennung}@schule.test`];
    const titel = einmalig('Beamer in der Aula');
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Ab 18 Uhr.', category: 'Sonstiges', class: '7a', due_date: `${inTagen(30)}T00:00:00Z`,
    });
    const admin = await person(browser, 'admin');
    await stelleBeteiligen(admin, id, 'Technik', falsch);
    const alterLink = await linkAusMail(id, falsch);
    mailserverLehntAb(id, falsch);

    await admin.goto(`/dashboard?antrag=${id}`);
    const antrag = admin.getByRole('region', { name: 'Gewählter Antrag' });
    await expect(antrag).toContainText(`Die E-Mail an Technik (${falsch}) kam nicht an.`);
    await expect(admin.getByRole('link', { name: titel })).toContainText('E-Mail kam nicht an: Technik');

    await admin.goto('/dashboard/einstellungen?bereich=abteilungen');
    await admin.getByRole('button', { name: 'Technik bearbeiten' }).click();
    const dialog = admin.getByRole('dialog', { name: 'Technik' });
    await expect(dialog).not.toContainText('Offene Anfragen');
    await dialog.getByLabel('Person (E-Mail)').fill(richtig);
    await expect(dialog).toContainText('Offene Anfragen gehen beim Speichern an diese Adresse.');
    await dialog.getByRole('button', { name: 'Speichern' }).click();
    await expect(snackbar(admin)).toContainText('Technik gespeichert.');

    // Die neue Person bekommt ihre eigene Anfrage und antwortet, der alte Link gilt nicht mehr.
    const stelle = await stelleOeffnet(browser, await linkAusMail(id, richtig));
    await expect(stelle.getByRole('heading', { name: titel })).toBeVisible();
    await (await stelleOeffnet(browser, alterLink)).getByText('Dieser Link ist ungültig oder abgelaufen.').waitFor();
    await admin.goto(`/dashboard?antrag=${id}`);
    await expect(antrag).toContainText('Wartet auf Technik');
    await expect(antrag).not.toContainText('kam nicht an');
});
