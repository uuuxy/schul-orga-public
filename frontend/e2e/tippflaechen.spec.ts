// Gate: Am Handy gehören die 48 × 48 Pixel um jedes Bedienelement ihm. Material 3: „touch
// targets at least 48 x 48 dp … can extend beyond the visual bounds of an element“; wie das hier
// geht, steht in styles/components.css („Tippfläche“). Anlass: Abmelden war 20 Pixel hoch, die
// Segmente „Neuer Antrag | Meine Anträge“ 38, die Symbolknöpfe 32 bis 40 (docs/ERLEDIGT.md, Schritt 9).
//
// Gemessen werden die Seiten, die man am Handy bedient: alles der Lehrkräfte und der Stellen,
// dazu Anträge, Kalender und Einstellungen der Schulleitung, das Menü der Antragsarten, das Menü
// einer Rolle, drei Dialoge und das Cockpit der Planung mit dem Menü einer Zelle und dem Blatt
// der Lehrkräfte.
// Ein Link im laufenden Satz zählt nicht (trefferflaeche.ts).
import { expect, test, type Locator, type Page } from '@playwright/test';
import { abfrageLaeuft, antragsart, antragsarten, apiPost, einmalig, fachHinzufuegen, handy, kollegium, linkAusMail, person, raumaenderung, stelleBeteiligen } from './hilfen';
import { tippflaechenMessen } from './trefferflaeche';

const funde: string[] = [];
let gemessen = 0;

/**
 * Misst, sobald die Seite steht: Das Zeichen ist da, kein Ladekreis dreht sich, und die Zahl der
 * Bedienelemente hat sich eine halbe Sekunde nicht geändert. Ohne das Letzte maß der Test beim
 * Unterrichtsbesuch 6 von 35 Elementen: Das Formular erscheint einen Moment nach der Antragsart.
 */
async function messen(seite: Page, wo: string, zeichen: Locator, bereich?: string) {
    await expect(zeichen.first(), wo).toBeVisible();
    await expect(seite.locator('.animate-spin'), wo).toHaveCount(0);
    let vorher = -1;
    let gleich = 0;
    await expect.poll(async () => {
        const { gemessen: jetzt } = await seite.evaluate(tippflaechenMessen, { ziel: 48, bereich, nurZaehlen: true });
        gleich = jetzt === vorher ? gleich + 1 : 0;
        vorher = jetzt;
        return gleich;
    }, { message: `${wo}: Die Seite kommt nicht zur Ruhe`, intervals: [125], timeout: 10_000 }).toBeGreaterThanOrEqual(4);
    const m = await seite.evaluate(tippflaechenMessen, { ziel: 48, bereich });
    gemessen += m.gemessen;
    funde.push(...m.funde.map((f) => `${wo}: „${f.name}“ (${f.groesse} px) – ${f.fremd.join(', ')}`));
}

test('Am Handy hat jedes Bedienelement 48 × 48 Pixel Tippfläche', async ({ browser }) => {
    test.setTimeout(180_000);
    const gast = await handy(browser);
    await gast.goto('/login');
    await messen(gast, 'Anmeldung', gast.getByRole('button', { name: 'Anmelden' }));

    // Die Lehrkraft: jede Antragsart, ihre Anträge mit dem Dialog zum Zurückziehen, Bearbeiten
    // und der Link aus der Eingangsbestätigung.
    const lehrkraft = await handy(browser, 'mueller');
    const raum = einmalig('Raum');
    const id = await raumaenderung(lehrkraft, raum);
    await lehrkraft.goto('/');
    const auswahl = lehrkraft.getByRole('list', { name: 'Antragsarten' }).getByRole('link');
    await messen(lehrkraft, 'Antragsarten', auswahl.first());
    await lehrkraft.getByRole('button', { name: /^Konto von/ }).click();
    await messen(lehrkraft, 'Konto-Menü', lehrkraft.getByRole('menu'), '[role="menu"]');
    for (const art of await antragsarten(lehrkraft)) {
        await antragsart(lehrkraft, art);
        await messen(lehrkraft, `Neuer Antrag, ${art}`, lehrkraft.getByRole('heading', { name: art }));
    }
    await lehrkraft.goto('/meine-antraege');
    await lehrkraft.getByRole('listitem').filter({ hasText: raum }).getByText('Angaben').click();
    await messen(lehrkraft, 'Meine Anträge', lehrkraft.getByText(raum).first());
    await lehrkraft.getByRole('listitem').filter({ hasText: raum }).getByRole('button', { name: 'Zurückziehen' }).click();
    await messen(lehrkraft, 'Zurückziehen', lehrkraft.getByRole('dialog'), 'dialog[open]');
    await lehrkraft.getByRole('dialog').getByRole('button', { name: 'Abbrechen' }).click();
    await lehrkraft.goto(`/antrag/${id}/bearbeiten`);
    await messen(lehrkraft, 'Bearbeiten', lehrkraft.getByRole('link', { name: 'Schließen' }));
    await lehrkraft.goto(await linkAusMail(id, 'mueller@schule.test', 'status'));
    await messen(lehrkraft, 'Link der Lehrkraft', lehrkraft.getByRole('heading', { name: raum }));

    // Die Einsatzwünsche Schritt für Schritt, mit laufender Abfrage und einem eigenen Fach (sonst
    // fehlen Fächer und Matrix), dazu das Menü einer Zelle. Eine eigene Lehrkraft, damit die
    // Planung der übrigen Tests unberührt bleibt.
    await abfrageLaeuft(await person(browser, 'admin'));
    await kollegium(browser, 'tippel');
    const planerin = await handy(browser, 'tippel');
    await fachHinzufuegen(planerin, 'Deutsch', 'Deutsch, 5f1');
    await planerin.goto('/meine-wuensche');
    for (let schritt = 1; ; schritt++) {
        await messen(planerin, `Einsatzwünsche, Schritt ${schritt}`, planerin.getByRole('button', { name: 'Zurück', exact: true }));
        const weiter = planerin.getByRole('button', { name: 'Weiter', exact: true });
        if ((await weiter.count()) === 0 || schritt > 8) break;
        await weiter.click();
    }
    // Die Zelle muss sich antippen lassen: Am Handy verdeckte sie die feste Spalte mit den
    // Fachnamen, solange die nicht umbrach (rund 300 Pixel breit).
    await planerin.goto('/meine-wuensche?schritt=wuensche');
    // Mit allen Fächern reicht die Matrix bis unter die Leiste: Ihre feste Spalte verdeckte „Zurück“.
    await planerin.getByRole('button', { name: 'Nur meine Fächer' }).click();
    await expect(planerin.getByRole('cell', { name: 'Mathematik, 5f1', exact: true })).toBeVisible();
    // Nicht über click(): Playwright scrollte, bis der Knopf frei liegt. Und erst nach dem Einblenden,
    // solange liegt die Matrix auf einer eigenen Ebene.
    const obenauf = await planerin.getByRole('button', { name: 'Zurück', exact: true }).evaluate(async (knopf) => {
        await Promise.all(document.getAnimations().map((a) => a.finished));
        const { x, y, width, height } = knopf.getBoundingClientRect();
        return knopf.contains(document.elementFromPoint(x + width / 2, y + height / 2));
    });
    expect(obenauf, 'Die untere Leiste liegt über der Matrix').toBe(true);
    await planerin.getByRole('button', { name: 'Nur meine Fächer' }).click();
    await planerin.getByRole('cell', { name: 'Deutsch, 5f1', exact: true }).click({ timeout: 5_000 });
    await messen(planerin, 'Wunsch für eine Zelle', planerin.getByRole('menu'), '[role="menu"]');
    await planerin.keyboard.press('Escape');
    await planerin.goto('/mein-unterricht');
    await messen(planerin, 'Mein Unterricht', planerin.getByRole('heading', { name: /^Mein Unterricht/ }));

    // Die Schulleitung: Eingang, Alle, das Antragsdetail mit dem Dialog „Stellen beteiligen“,
    // Planung, Kalender und Einstellungen.
    const schulleitung = await handy(browser, 'admin');
    await stelleBeteiligen(schulleitung, id, 'Technik', 'technik@schule.test');
    await schulleitung.goto('/dashboard');
    await messen(schulleitung, 'Eingang', schulleitung.getByRole('link').filter({ hasText: raum }));
    await schulleitung.goto('/dashboard?reiter=alle');
    await messen(schulleitung, 'Alle', schulleitung.getByRole('row').filter({ hasText: raum }));
    await schulleitung.goto(`/dashboard?reiter=alle&antrag=${id}`);
    const detail = schulleitung.getByRole('region', { name: 'Gewählter Antrag' });
    await messen(schulleitung, 'Antragsdetail', detail.getByText(raum));
    await detail.getByRole('button', { name: 'Stellen beteiligen' }).click();
    await messen(schulleitung, 'Stellen beteiligen', schulleitung.getByRole('dialog'), 'dialog[open]');
    await schulleitung.keyboard.press('Escape');
    await schulleitung.goto('/dashboard/planung');
    await messen(schulleitung, 'Planung', schulleitung.getByRole('heading', { name: '4. Abschließen' }));
    await schulleitung.getByRole('button', { name: 'An fehlende Abgaben erinnern' }).click();
    await messen(schulleitung, 'Erinnern', schulleitung.getByRole('dialog'), 'dialog[open]');
    await schulleitung.keyboard.press('Escape');
    await schulleitung.getByRole('link', { name: 'Klassen und Kurse bearbeiten' }).click();
    await messen(schulleitung, 'Klassen', schulleitung.getByRole('button', { name: /^Jahrgang 5, Förderstufe/ }));
    await schulleitung.getByRole('button', { name: 'Klassen hinzufügen' }).click();
    await messen(schulleitung, 'Klassen hinzufügen', schulleitung.getByRole('dialog'), 'dialog[open]');
    await schulleitung.keyboard.press('Escape');
    await schulleitung.getByRole('button', { name: /^Jahrgang 12/ }).click();
    await schulleitung.getByRole('button', { name: 'Stunden ändern' }).click();
    await messen(schulleitung, 'Kurse der Oberstufe', schulleitung.getByRole('dialog'), 'dialog[open]');
    await schulleitung.keyboard.press('Escape');
    await schulleitung.goto('/dashboard/planung?ansicht=cockpit');
    await messen(schulleitung, 'Cockpit', schulleitung.getByRole('cell', { name: 'Deutsch, 5f1', exact: true }));
    await schulleitung.getByRole('cell', { name: 'Deutsch, 5f1', exact: true }).click();
    await messen(schulleitung, 'Menü einer Zelle', schulleitung.getByRole('menu', { name: 'Zuteilen' }), '[role="menu"]');
    await schulleitung.getByRole('menuitem', { name: 'Andere Lehrkraft zuteilen …' }).click();
    await messen(schulleitung, 'Lehrkraft zuteilen', schulleitung.getByRole('dialog').getByRole('listitem'), 'dialog[open]');
    await schulleitung.keyboard.press('Escape');
    await schulleitung.goto('/dashboard/kalender');
    await messen(schulleitung, 'Kalender', schulleitung.getByRole('button', { name: 'Heute' }));
    await schulleitung.goto('/dashboard/kalender/zweige');
    await messen(schulleitung, 'Termine nach Zweig', schulleitung.getByRole('link', { name: 'Termine nach Zweig' }));
    await schulleitung.goto('/dashboard/einstellungen');
    await messen(schulleitung, 'Einstellungen', schulleitung.getByRole('navigation', { name: 'Bereiche der Einstellungen' }));
    for (const bereich of ['lehrer', 'rollen', 'abteilungen', 'kategorien']) {
        await schulleitung.goto(`/dashboard/einstellungen?bereich=${bereich}`);
        await messen(schulleitung, `Einstellungen, ${bereich}`, schulleitung.getByRole('button', { name: 'Zurück zu den Einstellungen' }));
    }
    // Das Menü einer Rolle und der Dialog einer Kategorie mit aufgeklappten Farben.
    await apiPost(schulleitung, '/api/admin/roles', { email: 'sekretariat@schule.test', role: 'staff' });
    await schulleitung.goto('/dashboard/einstellungen?bereich=rollen');
    await schulleitung.getByRole('button', { name: 'Rolle von sekretariat@schule.test ändern' }).click();
    await messen(schulleitung, 'Menü einer Rolle', schulleitung.getByRole('menu'), '[role="menu"]:popover-open');
    await schulleitung.keyboard.press('Escape');
    await schulleitung.goto('/dashboard/einstellungen?bereich=kategorien');
    await schulleitung.getByRole('button', { name: 'Kategorie hinzufügen' }).click();
    await schulleitung.getByRole('dialog').getByRole('button', { name: 'Farbe ändern' }).click();
    await messen(schulleitung, 'Neue Kategorie', schulleitung.getByRole('dialog'), 'dialog[open]');
    await schulleitung.keyboard.press('Escape');

    // Die Stelle: der Link aus ihrer Mail und, angemeldet, ihre Freigaben.
    const stelle = await handy(browser);
    await stelle.goto(await linkAusMail(id, 'technik@schule.test'));
    await messen(stelle, 'Link der Stelle', stelle.getByRole('region', { name: 'Ihre Antwort' }));
    const technik = await handy(browser, 'technik');
    await technik.goto('/meine-freigaben');
    await messen(technik, 'Meine Freigaben', technik.getByText(raum));
    // „Mein Zweig“ zeigt dieselbe Liste wie „Termine nach Zweig“, dort dazu die Zweige zum Auswählen.
    await schulleitung.goto('/dashboard/kalender/zweige');
    await messen(schulleitung, 'Termine nach Zweig', schulleitung.getByRole('group', { name: 'Zweig' }));

    // Selbstschutz: Bricht eine Navigation, misst der Test still nichts mehr. Grob, ohne Zahl festzuschreiben.
    expect(gemessen, 'Fast nichts gemessen: Vermutlich bricht eine Navigation.').toBeGreaterThan(200);
    expect(funde, `Tippflächen unter 48 × 48 Pixel. Behebung: .btn-*, .m3-chip oder .tippflaeche (styles/components.css) und genug Abstand zum Nachbarn.\n\n${funde.join('\n')}`).toEqual([]);
});
