// Das Cockpit zeigt, was noch zu verteilen ist (docs/ERLEDIGT.md, Schritt 5). Früher stand je Fach nur
// die höchste Stundenzahl über alle Jahrgänge da, und eine offene Zelle sah aus wie eine Klasse,
// die das Fach gar nicht hat.
import { expect, test, type Page } from '@playwright/test';
import { abfrageLaeuft, apiPost, fachHinzufuegen, kollegium, person, schuljahr } from './hilfen';

const ZELLE = 'Deutsch, 5f1';
const fach = (seite: Page, name: string) => seite.getByRole('rowheader', { name: new RegExp(`^${name}`) });

test('Offene Stunden gehen beim Zuteilen sofort zurück, nur die Schulleitung sieht sie', async ({ browser }) => {
    await kollegium(browser, 'fuchs');
    const fuchs = await person(browser, 'fuchs');
    const leitung = await person(browser, 'admin');
    await abfrageLaeuft(leitung);
    await leitung.getByRole('link', { name: 'Cockpit öffnen' }).click();
    await leitung.getByLabel('Zweig', { exact: true }).selectOption('Förderstufe'); // nur die 5f1

    const zelle = leitung.getByRole('cell', { name: ZELLE, exact: true });
    const klasse = leitung.getByRole('columnheader', { name: /^5f1/ });
    await expect(zelle).toContainText('5 Std.');
    await expect(fach(leitung, 'Deutsch')).toContainText('5 Std. offen');
    const offen = async () => Number((await klasse.innerText()).match(/(\d+) Std\. offen/)?.[1]);
    const vorher = await offen();
    expect(vorher).toBeGreaterThan(5);

    // Was in Jahrgang 5 keine Stunden hat, steht nicht da: Sonderrollen nicht und Chemie nicht.
    await expect(fach(leitung, 'Klassenleitung')).toContainText('1 Std. offen');
    for (const ohne of ['Ganztagsangebot', 'Tutorium', 'Chemie']) await expect(fach(leitung, ohne)).toHaveCount(0);

    await leitung.getByRole('listitem', { name: /^FUC,/ }).dragTo(zelle);
    const chip = zelle.getByRole('listitem', { name: 'FUC, zugeteilt' });
    await expect(chip).toBeVisible();
    await expect(zelle).not.toContainText('Std.');
    await expect(fach(leitung, 'Deutsch')).toContainText('alles verteilt');
    expect(await offen()).toBe(vorher - 5);

    await leitung.getByRole('button', { name: 'Mehr Aktionen' }).click();
    await leitung.getByRole('menuitem', { name: 'Offene Stunden' }).click();
    const uebersicht = leitung.getByRole('dialog', { name: /^Offene Stunden/ });
    await expect(uebersicht.getByRole('columnheader', { name: 'Jahrgang 5' })).toBeVisible();
    await expect(uebersicht.getByRole('row', { name: /^Mathematik/ }).getByRole('cell').first()).toHaveText(/^\s*\d+\s*$/);
    await expect(uebersicht.getByRole('row', { name: /^Deutsch/ }).getByRole('cell').first()).toContainText('alles verteilt');
    await uebersicht.getByRole('button', { name: 'Schließen' }).click();

    // Die Lehrkraft sieht die Stunden des Fachs, aber nicht, dass sie schon vergeben sind.
    await fachHinzufuegen(fuchs, 'Deutsch', ZELLE);
    await expect(fuchs.getByRole('cell', { name: ZELLE, exact: true })).toContainText('5 Std.');
    await expect(fach(fuchs, 'Deutsch')).toHaveText(/^\s*Deutsch\s*$/);
    await expect(fuchs.getByRole('columnheader', { name: '5f1', exact: true })).toBeVisible();

    await chip.getByRole('button', { name: 'Zuteilung von FUC entfernen' }).click();
    await expect(fach(leitung, 'Deutsch')).toContainText('5 Std. offen');
    expect(await offen()).toBe(vorher);
});

// Mit allen Klassen auf einmal war die Matrix zu breit, um darin zu arbeiten.
test('Das Cockpit startet im ersten Jahrgang und bietet nur Jahrgänge des gewählten Zweigs an', async ({ browser }) => {
    const leitung = await person(browser, 'admin');
    const school_year = schuljahr();
    for (const [jahrgang, zweig] of [[5, 'F'], [9, 'H']] as const)
        await apiPost(leitung, '/api/planung/klassen', { school_year, jahrgang, zweig, anzahl: 1 }, 'PUT');
    await leitung.goto(`/dashboard/planung?ansicht=cockpit&jahr=${school_year}`);

    const jahrgang = leitung.getByLabel('Jahrgang', { exact: true });
    const zweig = leitung.getByLabel('Zweig', { exact: true });
    const spalte = (name: string) => leitung.getByRole('columnheader', { name: new RegExp(`^${name}`) });
    await expect(jahrgang).toHaveValue('5');
    await expect(spalte('5f1')).toBeVisible();
    await expect(spalte('9h1')).toHaveCount(0);

    // Im Hauptschulzweig gibt es keinen Jahrgang 5: Der Filter springt auf den ersten, den es gibt.
    await zweig.selectOption('Hauptschulzweig');
    await expect(jahrgang).toHaveValue('9');
    await expect(jahrgang.getByRole('option', { name: 'Jahrgang 5', exact: true })).toHaveCount(0);
    await expect(spalte('9h1')).toBeVisible();
    await expect(spalte('5f1')).toHaveCount(0);

    await zweig.selectOption('Alle');
    await expect(jahrgang).toHaveValue('5');
    await jahrgang.selectOption('Alle');
    await expect(spalte('5f1')).toBeVisible();
    await expect(spalte('9h1')).toBeVisible();
});

// Der Vorschlag rechnet mit allen drei Stufen und den Stunden der Lehrkräfte, im Server. Das Cockpit
// zeigt ihn, wie es nach dem Übernehmen aussähe, und rechnet mit, was inzwischen dazukommt.
test('Der Vorschlag zeigt, was er zuteilt und was offen bleibt, und speichert erst beim Übernehmen', async ({ browser }) => {
    const leitung = await person(browser, 'admin');
    await abfrageLaeuft(leitung);
    await kollegium(browser, 'adler', 'bach');
    const [adler, bach] = [await person(browser, 'adler'), await person(browser, 'bach')];
    const wuenschen = async (lehrkraft: Page, klasse: string, stufe: RegExp) => {
        await lehrkraft.getByRole('cell', { name: `Englisch, ${klasse}`, exact: true }).click();
        await lehrkraft.getByRole('menuitemradio', { name: stufe }).click();
        await expect(lehrkraft.getByRole('cell', { name: `Englisch, ${klasse}`, exact: true }).getByRole('listitem')).toHaveCount(1);
    };
    await fachHinzufuegen(adler, 'Englisch', 'Englisch, 5f1');
    await wuenschen(adler, '5f1', /Gern/);

    await leitung.goto(`/dashboard/planung?ansicht=cockpit&jahr=${schuljahr()}`);
    const menue = async (eintrag: string) => {
        await leitung.getByRole('button', { name: 'Mehr Aktionen' }).click();
        await leitung.getByRole('menuitem', { name: eintrag }).click();
    };
    const zelle = leitung.getByRole('cell', { name: 'Englisch, 5f1', exact: true });
    await menue('Vorschlag ansehen');
    const leiste = leitung.getByRole('region', { name: 'Vorschlag' });
    await expect(zelle.getByRole('listitem', { name: 'ADL, vorgeschlagen, Wunsch Gern' })).toBeVisible();

    const ansicht = (name: string) => leiste.getByRole('button', { name, exact: true }).click();
    const liste = (name: string) => leitung.getByRole('region', { name });
    await ansicht('Zuteilungen');
    await expect(leitung.getByRole('listitem').filter({ hasText: 'Englisch' })).toContainText('5f1: ADL');
    await ansicht('Offen');
    await expect(liste('Konflikte')).toHaveCount(0);
    await expect(liste('Lücken')).toContainText('Mathematik');
    await expect(liste('Lücken')).not.toContainText('Chemie'); // erst ab Jahrgang 7, gefiltert ist der fünfte

    // Während der Vorschlag offen ist, trägt sich eine zweite Lehrkraft genauso gern ein.
    await fachHinzufuegen(bach, 'Englisch', 'Englisch, 5f1');
    await bach.getByRole('cell', { name: 'Englisch, 5f1', exact: true }).click();
    await bach.getByRole('menuitemradio', { name: 'Gern', exact: true }).click();
    await expect(liste('Konflikte')).toContainText('5f1: ADL, BAC');

    // Den Konflikt löst die Schulleitung von Hand. Übernehmen teilt den Rest zu und lässt das stehen.
    await ansicht('Matrix');
    await zelle.click({ position: { x: 4, y: 4 } });
    await leitung.getByRole('menuitem', { name: 'BAC zuteilen (Gern)' }).click();
    await expect(zelle.getByRole('listitem', { name: 'BAC, zugeteilt, Wunsch Gern' })).toBeVisible();
    await leiste.getByRole('button', { name: 'Übernehmen' }).click();
    await expect(leiste).toHaveCount(0);
    await expect(zelle.getByRole('listitem', { name: 'BAC, zugeteilt, Wunsch Gern' })).toBeVisible();
    await expect(zelle.getByRole('listitem', { name: 'ADL, Wunsch Gern' })).toBeVisible();
});
