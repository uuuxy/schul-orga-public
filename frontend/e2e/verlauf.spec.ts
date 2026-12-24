// Der Verlauf wird aufgezeichnet (docs/ERLEDIGT.md, Schritt 8): Was geschehen ist, bleibt stehen,
// auch wenn die Schulleitung umentscheidet und wieder öffnet. Schulleitung, Lehrkraft und die
// Stellen über ihren Link sehen denselben Verlauf.
import { expect, test } from '@playwright/test';
import { apiPost, einmalig, inTagen, linkAusMail, person, stelleAntwortet, stelleBeteiligen, stelleOeffnet } from './hilfen';

test('Umentscheiden und Wiederöffnen löschen nichts, alle sehen denselben Verlauf', async ({ browser }) => {
    const titel = einmalig('Sportfest');
    const lehrkraft = await person(browser, 'mueller');
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: titel, description: 'Sportfest im Stadion.', category: 'Tagesexkursion', class: '6b',
        due_date: `${inTagen(30)}T00:00:00Z`, schedule_matched: true, compliance_verified: true,
       
    });
    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', 'hausmeister@schule.test');
    const beteiligte: { role: string; email: string }[] = await (await schulleitung.request.get(`/api/tasks/${id}/approvals`)).json();
    const zweigleitung = beteiligte.find((b) => b.role === 'Zweigleitung')!;

    // Der Hausmeister sieht über seinen Link, wer außer ihm gefragt ist, und stimmt zu.
    const hausmeister = await stelleOeffnet(browser, await linkAusMail(id, 'hausmeister@schule.test'));
    await expect(hausmeister.getByRole('region', { name: 'Verlauf' })).toContainText('Zweigleitung – angefragt, Antwort steht aus');
    await stelleAntwortet(hausmeister, 'Zustimmen');

    // Die Schulleitung genehmigt, ohne auf die Zweigleitung zu warten, lehnt doch ab und öffnet
    // wieder. Vorher löschte Wiederöffnen die Antwort des Hausmeisters.
    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    const dialog = schulleitung.getByRole('dialog');
    await detail.getByRole('button', { name: 'Genehmigen' }).click();
    await dialog.getByRole('button', { name: 'Genehmigen' }).click();
    await detail.getByRole('button', { name: 'Doch ablehnen' }).click();
    await dialog.getByRole('textbox').fill('Die Halle ist doch belegt.');
    await dialog.getByRole('button', { name: 'Ablehnen' }).click();
    await detail.getByRole('button', { name: 'Wieder öffnen' }).click();

    const schritte = [
        /Eingereicht/,
        /Zweigleitung – angefragt, Antwort steht aus/,
        /Hausmeister – angefragt(?!,)/,
        /Hausmeister – hat zugestimmt/,
        /Schulleitung – genehmigt/,
        /Schulleitung – doch abgelehnt: Die Halle ist doch belegt\./,
        /Schulleitung – wieder geöffnet/,
    ];
    await expect(detail.getByRole('region', { name: 'Verlauf' }).getByRole('listitem')).toHaveText([
        ...schritte,
        /Schulleitung – entscheidet, sobald alle Stellen geantwortet haben/,
    ]);

    // Die Lehrkraft sieht denselben Verlauf.
    await lehrkraft.goto('/meine-antraege');
    await expect(lehrkraft.getByRole('listitem').filter({ hasText: titel }).getByRole('listitem')).toHaveText([
        ...schritte,
        /Schulleitung – entscheidet/,
    ]);

    // Der Link der Zweigleitung gilt nach dem Wiederöffnen wieder; ihr Einwand kommt dazu.
    const zweig = await stelleOeffnet(browser, await linkAusMail(id, zweigleitung.email));
    await stelleAntwortet(zweig, 'Einwand', 'Am selben Tag sind Klassenarbeiten.');
    await expect(detail.getByRole('region', { name: 'Verlauf' }).getByRole('listitem')).toHaveText([
        /Eingereicht/,
        /Zweigleitung – angefragt(?!,)/,
        ...schritte.slice(2),
        /Zweigleitung – Einwand: Am selben Tag sind Klassenarbeiten\./,
        /Schulleitung – Entscheidung ausstehend/,
    ]);
});
