// Beteiligte sehen ihren Antrag vor und nach ihrer Antwort (docs/ERLEDIGT.md, Schritt 8): Der Link
// aus der Mail gilt nach der Antwort weiter, die Antwort lässt sich bis zur Entscheidung ändern,
// danach ist eine offene Antwort nicht mehr nötig.
import { expect, test } from '@playwright/test';
import { apiPost, einmalig, inTagen, linkAusMail, person, stelleAntwortet, stelleBeteiligen, stelleOeffnet } from './hilfen';

test('Einwand zurücknehmen über denselben Link, nach der Entscheidung nur noch lesen', async ({ browser }) => {
    const titel = einmalig('Wandertag');
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Wanderung zum Stausee.', category: 'Tagesexkursion', class: '7c',
        due_date: `${inTagen(30)}T00:00:00Z`, schedule_matched: true, compliance_verified: true,
        details: JSON.stringify({ destination: 'Stausee' }),
    });
    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', 'hausmeister@schule.test');
    const beteiligte: { role: string; email: string }[] = await (await schulleitung.request.get(`/api/tasks/${id}/approvals`)).json();
    const zweigleitung = beteiligte.find((b) => b.role === 'Zweigleitung')!;

    // Der Hausmeister erhebt einen Einwand, öffnet den Link später wieder und stimmt doch zu.
    const linkHausmeister = await linkAusMail(id, 'hausmeister@schule.test');
    const hausmeister = await stelleOeffnet(browser, linkHausmeister);
    await expect(hausmeister.getByRole('heading', { level: 1 })).toHaveText(titel);
    await stelleAntwortet(hausmeister, 'Einwand', 'Die Halle ist belegt.');
    await hausmeister.goto(linkHausmeister);
    const antwort = hausmeister.getByRole('region', { name: 'Ihre Antwort' });
    await expect(antwort).toContainText('Sie haben einen Einwand erhoben: „Die Halle ist belegt.“');
    await antwort.getByRole('button', { name: 'Antwort ändern' }).click();
    await stelleAntwortet(hausmeister, 'Zustimmen', 'Die Halle ist doch frei.');

    // Die Schulleitung sieht beide Antworten im Verlauf und genehmigt.
    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await expect(detail.getByRole('region', { name: 'Verlauf' }).getByRole('listitem')).toContainText([
        /Hausmeister – Einwand: Die Halle ist belegt\./,
        /Hausmeister – hat zugestimmt: Die Halle ist doch frei\./,
    ]);
    await detail.getByRole('button', { name: 'Genehmigen' }).click();
    await schulleitung.getByRole('dialog').getByRole('button', { name: 'Genehmigen' }).click();
    await expect(detail.getByRole('button', { name: 'Wieder öffnen' })).toBeVisible();

    // Danach lesen die Stellen nur noch; wer nicht geantwortet hat, muss es nicht mehr.
    await hausmeister.goto(linkHausmeister);
    await expect(antwort).toHaveText('Die Schulleitung hat den Antrag genehmigt. Sie haben zugestimmt: „Die Halle ist doch frei.“');
    await expect(antwort.getByRole('button')).toHaveCount(0);
    const zweig = await stelleOeffnet(browser, await linkAusMail(id, zweigleitung.email));
    await expect(zweig.getByRole('region', { name: 'Ihre Antwort' })).toHaveText(
        'Die Schulleitung hat den Antrag genehmigt. Ihre Antwort ist nicht mehr nötig.',
    );
    await expect(zweig.getByRole('region', { name: 'Verlauf' })).toContainText('Zweigleitung – angefragt, Antwort nicht mehr nötig');
});

test('Meine Freigaben: angemeldet sieht die Stelle ihre Anträge und antwortet ohne Link', async ({ browser }) => {
    const titel = einmalig('Projekttag');
    const name = `technik-${Date.now().toString(36)}`;
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Projekttag Robotik.', category: 'Tagesexkursion', class: '9a',
        due_date: `${inTagen(20)}T00:00:00Z`, schedule_matched: true, compliance_verified: true,
        details: JSON.stringify({ destination: 'Labor' }),
    });
    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Technik', `${name}@schule.test`);

    // Am Handy: Wer beteiligt ist, findet „Freigaben“ in der Leiste unten.
    const technik = await person(browser, name, { width: 390, height: 844 });
    await technik.getByRole('link', { name: /^Meine Freigaben, 1 / }).click();
    await expect(technik.getByRole('heading', { name: 'Ihre Antwort ist gefragt (1)' })).toBeVisible();
    const karte = technik.getByRole('listitem', { name: titel });
    await expect(karte).toContainText('Beteiligt als Technik');
    await expect(karte).toContainText('Technik – angefragt, Antwort steht aus');
    await stelleAntwortet(karte, 'Einwand', 'Der Beamer ist in Reparatur.');
    await expect(technik.getByRole('heading', { name: 'Beantwortet oder abgeschlossen (1)' })).toBeVisible();
    expect(await technik.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);

    // Die Schulleitung sieht den Einwand; die Lehrkraft ohne Beteiligung hat das Ziel „Meine Freigaben“ nicht.
    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    await expect(schulleitung.getByRole('region', { name: 'Gewählter Antrag' })).toContainText('Technik – Einwand: Der Beamer ist in Reparatur.');
    await lehrkraft.goto('/meine-antraege');
    await expect(lehrkraft.getByRole('link', { name: 'Meine Anträge' })).toBeVisible();
    await expect(lehrkraft.getByRole('link', { name: 'Meine Freigaben' })).toHaveCount(0);
});
