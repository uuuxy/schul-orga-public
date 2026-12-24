// Die Zweigleitung ist eine Stelle wie alle anderen (docs/ERLEDIGT.md, Schritt 8): Beim Einreichen
// bekommt sie ihre Anfrage-Mail mit Link, im Eingang steht, dass auf sie gewartet wird, und gleich
// wer zuerst antwortet, liegt der Antrag erst zur Entscheidung, wenn alle geantwortet haben.
import { expect, test } from '@playwright/test';
import { apiPost, einmalig, inTagen, linkAusMail, mailsAn, person, stelleAntwortet, stelleBeteiligen, stelleOeffnet } from './hilfen';

interface Beteiligung {
    role: string;
    email: string;
    status: string;
}

test('Erst der Hausmeister, dann die Zweigleitung: Ihr Link gilt weiter, ihr Einwand steht im Verlauf', async ({ browser }) => {
    const titel = einmalig('Wandertag');
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Wanderung zum Feldberg.', category: 'Tagesexkursion', class: '5a',
        due_date: `${inTagen(30)}T00:00:00Z`, schedule_matched: true, compliance_verified: true,
       
    });

    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', 'hausmeister@schule.test');
    const beteiligte: Beteiligung[] = await (await schulleitung.request.get(`/api/tasks/${id}/approvals`)).json();
    const zweigleitung = beteiligte.find((b) => b.role === 'Zweigleitung');
    expect(zweigleitung?.status, 'Zweigleitung beim Einreichen angefragt').toBe('PendingApproval');

    await schulleitung.goto('/dashboard');
    const inAbstimmung = schulleitung.getByRole('list', { name: 'In Abstimmung' }).getByRole('link').filter({ hasText: titel });
    await expect(inAbstimmung).toContainText('Wartet auf Zweigleitung, Hausmeister');

    // Vorher sprang der Antrag mit der ersten Antwort zur Entscheidung, und der Link der
    // Zweigleitung meldete „ungültig“.
    const hausmeister = await stelleOeffnet(browser, await linkAusMail(id, 'hausmeister@schule.test'));
    await stelleAntwortet(hausmeister, 'Zustimmen');
    await expect(inAbstimmung).toContainText(/Wartet auf Zweigleitung\sseit/);

    const linkZweigleitung = await linkAusMail(id, zweigleitung!.email);
    const zweig = await stelleOeffnet(browser, linkZweigleitung);
    await stelleAntwortet(zweig, 'Einwand', 'Am selben Tag ist die Klassenarbeit.');

    // Ohne Neuladen: Der Antrag liegt zur Entscheidung, mit dem Einwand der Zweigleitung.
    await expect(inAbstimmung).toHaveCount(0);
    const zurEntscheidung = schulleitung.getByRole('link').filter({ hasText: titel });
    await expect(zurEntscheidung).toContainText('Einwand: Zweigleitung');
    await zurEntscheidung.click();
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await expect(detail).toContainText('Zweigleitung: Am selben Tag ist die Klassenarbeit.');
    await expect(detail).toContainText('hat zugestimmt');
    await expect(detail).toContainText('Einwand: Am selben Tag ist die Klassenarbeit.');

    // Der Link gilt nach der Antwort weiter: Die Zweigleitung sieht ihren Einwand. Vorher war er
    // mit der Antwort verbraucht.
    const nochmal = await stelleOeffnet(browser, linkZweigleitung);
    await expect(nochmal.getByRole('region', { name: 'Ihre Antwort' })).toContainText(
        'Sie haben einen Einwand erhoben: „Am selben Tag ist die Klassenarbeit.“',
    );
    await expect(nochmal.getByRole('region', { name: 'Verlauf' })).toContainText('Zweigleitung – Einwand: Am selben Tag ist die Klassenarbeit.');
});

// Ein Antrag für Klassen mehrerer Zweige fragte nur die erste Zweigleitung.
test('Klassen aus zwei Zweigen: Beide Zweigleitungen werden gefragt, weitere Stellen wählt die Schulleitung im Dialog', async ({ browser }) => {
    const schulleitung = await person(browser, 'admin');
    const zweige = { realschule: 'Realschule', hauptschule: 'Hauptschule' };
    for (const [id, name] of Object.entries(zweige)) await apiPost(schulleitung, '/api/admin/departments', { id, name, manager_email: `${id}@schule.test`, art: 'zweig' });
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: einmalig('Wandertag'), description: 'Wanderung zum Feldberg.', category: 'Tagesexkursion', class: '8R1, 8H1',
        due_date: `${inTagen(30)}T00:00:00Z`, schedule_matched: true, compliance_verified: true,
    });
    await expect.poll(() => mailsAn(id, 'realschule@schule.test')).toContain('/approval/');
    await expect.poll(() => mailsAn(id, 'hauptschule@schule.test')).toContain('/approval/');

    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await expect(detail).toContainText('Wartet auf Zweigleitung Realschule, Zweigleitung Hauptschule');
    await detail.getByRole('button', { name: 'Stellen beteiligen' }).click();
    const dialog = schulleitung.getByRole('dialog', { name: 'Stellen beteiligen' });
    await expect(dialog.getByRole('region', { name: 'Beteiligt' }).getByRole('listitem')).toHaveCount(2);
    await expect(dialog.getByRole('region', { name: 'Weitere Stellen' })).not.toContainText('Zweigleitung Realschule');

    // Aufräumen: Andere Tests erwarten keine Adressen an diesen Zweigen.
    for (const [zweig, name] of Object.entries(zweige)) await apiPost(schulleitung, '/api/admin/departments', { id: zweig, name, manager_email: '', art: 'zweig' });
});

// Bis zum 24.12.2026 blieb die Leitung des alten Zweigs gefragt, und die des neuen erfuhr nichts.
test('Ändert die Lehrkraft die Klasse, wird die Zweigleitung des neuen Zweigs gefragt statt der alten', async ({ browser }) => {
    const schulleitung = await person(browser, 'admin');
    const zweige = { realschule: 'Realschule', hauptschule: 'Hauptschule' };
    for (const [id, name] of Object.entries(zweige)) await apiPost(schulleitung, '/api/admin/departments', { id, name, manager_email: `${id}@schule.test`, art: 'zweig' });
    const lehrkraft = await person(browser, 'mueller');
    const ziel = einmalig('Feldberg');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: `Tagesexkursion: ${ziel}`, description: '', category: 'Tagesexkursion', class: '8R1',
        due_date: `${inTagen(30)}T00:00:00Z`, schedule_matched: true, compliance_verified: true,
        details: JSON.stringify({ destination: ziel, school_hours: '1-6', start_time: '08:00', end_time: '13:15' }),
    });
    const alterLink = await linkAusMail(id, 'realschule@schule.test');

    await lehrkraft.goto(`/antrag/${id}/bearbeiten`);
    await lehrkraft.getByLabel('Klasse / Kurs').fill('8H1');
    await lehrkraft.getByRole('button', { name: 'Änderungen speichern' }).click();
    const karte = lehrkraft.getByRole('listitem').filter({ hasText: ziel });
    await expect(karte).toContainText('Zweigleitung Realschule – nicht mehr beteiligt');
    await expect(karte).toContainText('Zweigleitung Hauptschule – angefragt, Antwort steht aus');

    // Die neue bekommt eine Mail, ihre Anfrage; der Link der alten gilt nicht mehr.
    await linkAusMail(id, 'hauptschule@schule.test');
    expect(mailsAn(id, 'hauptschule@schule.test')).not.toContain('hat den Antrag geändert');
    await (await stelleOeffnet(browser, alterLink)).getByText('Dieser Link ist ungültig oder abgelaufen.').waitFor();

    // Aufräumen: Andere Tests erwarten keine Adressen an diesen Zweigen.
    for (const [zweig, name] of Object.entries(zweige)) await apiPost(schulleitung, '/api/admin/departments', { id: zweig, name, manager_email: '', art: 'zweig' });
});
