// Fällt das Versandkonto aus, sehen die Anträge aus wie immer, nur weiß keine Stelle von ihrer Anfrage.
import { expect, test } from '@playwright/test';
import { einmalig, mailsBleibenLiegen, mailsGehenHinaus, person, raumaenderung } from './hilfen';

test('Bleiben E-Mails liegen, steht das über den Anträgen, und sind sie draußen, ist der Hinweis weg', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const schulleitung = await person(browser, 'admin');
    const hinweis = schulleitung.getByRole('status').filter({ hasText: 'nicht hinaus' });
    const betreff = einmalig('Liegt');
    await expect(schulleitung.getByRole('heading', { level: 1, name: 'Anträge' })).toBeVisible();
    await expect(hinweis).toHaveCount(0);

    mailsBleibenLiegen(betreff, 2);
    await raumaenderung(lehrkraft, einmalig('Raum')); // mit jedem neuen Antrag sieht die Seite nach
    await expect(hinweis).toContainText('2 E-Mails gehen nicht hinaus, die erste wartet seit');
    await schulleitung.getByRole('link', { name: 'Alle', exact: true }).click();
    await expect(hinweis).toBeVisible();

    mailsGehenHinaus(betreff);
    await raumaenderung(lehrkraft, einmalig('Raum'));
    await expect(hinweis).toHaveCount(0);
});
