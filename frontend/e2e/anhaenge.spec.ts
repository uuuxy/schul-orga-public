// Wer an einem Antrag beteiligt ist, öffnet auch seine Anhänge, unter ihrem richtigen Namen. Vorher
// sah sie nur die Schulleitung: Die Stelle sollte zustimmen, ohne den Elternbrief zu kennen.
import { expect, test } from '@playwright/test';
import { einmalig, linkAusMail, pdfHochladen, person, raumaenderung, stelleBeteiligen, stelleOeffnet } from './hilfen';

test('Lehrkraft, Stelle und Schulleitung öffnen den Anhang, sonst niemand', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const raum = einmalig('Raum');
    const anhang = await pdfHochladen(lehrkraft, 'Raumplan Übersicht.pdf');
    const id = await raumaenderung(lehrkraft, raum, [anhang]);
    const schulleitung = await person(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Hausmeister', 'hausmeister@schule.test');

    await lehrkraft.goto('/meine-antraege');
    const zeile = lehrkraft.getByRole('listitem').filter({ hasText: raum }).first();
    await zeile.getByText('Angaben').click();
    await schulleitung.goto(`/dashboard?antrag=${id}`);
    const angemeldet = await person(browser, 'hausmeister');
    await angemeldet.goto('/meine-freigaben');
    const perLink = await stelleOeffnet(browser, await linkAusMail(id, 'hausmeister@schule.test'));

    for (const [wer, seite, bereich] of [
        ['Lehrkraft', lehrkraft, zeile],
        ['Schulleitung', schulleitung, schulleitung.getByRole('region', { name: 'Gewählter Antrag' })],
        ['Stelle, angemeldet', angemeldet, angemeldet.getByRole('main')],
        ['Stelle, über den Link', perLink, perLink.getByRole('main')],
    ] as const) {
        const datei = bereich.getByRole('link', { name: 'Raumplan Übersicht.pdf' });
        await expect(datei, wer).toBeVisible();
        const antwort = await seite.request.get((await datei.getAttribute('href')) ?? '');
        expect(antwort.status(), wer).toBe(200);
        expect(antwort.headers()['content-type'], wer).toBe('application/pdf');
        expect(antwort.headers()['content-disposition'], wer).toContain("filename*=utf-8''Raumplan%20%C3%9Cbersicht.pdf");
    }

    const fremd = await person(browser, 'berger');
    expect((await fremd.request.get(`/api/tasks/${id}/anhaenge/${anhang}`)).status()).toBe(404);
});
