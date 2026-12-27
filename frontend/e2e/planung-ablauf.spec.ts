// Der Jahresablauf der Planung (docs/ERLEDIGT.md, Schritt 5), einmal ganz durch und im nächsten
// Schuljahr, damit die übrigen Tests ihres behalten: Klassen anlegen, die Abfrage im Testmodus
// starten, eine Abgabe, die Erinnerung, zuteilen, veröffentlichen, zurücknehmen, fortschreiben.
import { expect, test, type Page } from '@playwright/test';
import { apiPost, inTagen, kollegium, person, planungsmailsAn, schuljahr, snackbar } from './hilfen';

const JAHR = schuljahr(1);

/** Die Zeile der Planungsseite mit diesem Titel, etwa „Abgaben“. */
const zeile = (seite: Page, titel: string) => seite.getByRole('listitem').filter({ has: seite.getByText(titel, { exact: true }) });

async function bestaetigen(seite: Page, frage: string | RegExp, verb: string): Promise<void> {
    await seite.getByRole('dialog', { name: frage }).getByRole('button', { name: verb, exact: true }).click();
}

test('Ein Planungsjahr vom Anlegen der Klassen bis zur Veröffentlichung', async ({ browser }) => {
    test.setTimeout(120_000);
    await kollegium(browser, 'ahrens', 'berger');
    const anna = await person(browser, 'ahrens'); // gibt ab
    const bernd = await person(browser, 'berger'); // vergisst es
    const leitung = await person(browser, 'admin');

    // 1. Vorbereiten: Das nächste Schuljahr ist leer und fängt mit der Vorlage an.
    await leitung.goto('/dashboard/planung');
    await leitung.getByRole('group', { name: 'Schuljahr' }).getByRole('button', { name: JAHR }).click();
    await expect(zeile(leitung, 'Klassen und Kurse')).toContainText('Noch keine Klassen');
    await expect(zeile(leitung, 'Cockpit')).toContainText('Zuerst die Klassen anlegen');
    await leitung.getByRole('link', { name: 'Klassen und Kurse bearbeiten' }).click();
    await leitung.getByRole('button', { name: 'Vorlage übernehmen' }).click();
    await expect(leitung.getByRole('heading', { name: 'Klassen (62)' })).toBeVisible();
    await leitung.getByRole('button', { name: 'Jahrgang 5, Förderstufe: 4 Klassen ändern' }).click();
    await leitung.getByLabel('Anzahl Klassen').fill('1');
    await leitung.getByRole('button', { name: 'Speichern' }).click();
    await expect(leitung.getByRole('heading', { name: 'Klassen (59)' })).toBeVisible();
    await leitung.getByRole('link', { name: 'Zurück zur Planung' }).click();
    await expect(zeile(leitung, 'Klassen und Kurse')).toContainText('59 Klassen mit');

    // 2. Wünsche sammeln. Der Testmodus ist an: Die Abfrage läuft, aber niemand bekommt eine Mail.
    // Ein zweites Fenster hat denselben Dialog offen, Anna die Startseite.
    const zweites = await person(browser, 'admin');
    await zweites.goto(`/dashboard/planung?jahr=${JAHR}`);
    await zweites.getByRole('button', { name: 'Abfrage starten' }).click();
    await anna.goto('/');
    await leitung.getByRole('button', { name: 'Abfrage starten' }).click();
    const start = leitung.getByRole('dialog', { name: `Einsatzwünsche ${JAHR} abfragen` });
    await expect(start.getByRole('switch', { name: 'Testmodus: keine E-Mails senden' })).toBeChecked();
    await start.getByLabel('Frist').fill(inTagen(14));
    await start.getByRole('button', { name: 'Abfrage starten' }).click();
    await expect(snackbar(leitung)).toContainText('Testmodus, keine E-Mail verschickt.');
    await expect(zeile(leitung, 'Frist')).toContainText('noch 14 Tage');
    const nochmal = zweites.getByRole('dialog', { name: `Einsatzwünsche ${JAHR} abfragen` });
    await nochmal.getByText('Testmodus: keine E-Mails senden').click();
    await nochmal.getByRole('button', { name: 'Abfrage starten' }).click();
    await bestaetigen(zweites, /^E-Mail an \d+ Lehrkr(aft|äfte) senden\?$/, 'Senden');
    await expect(snackbar(zweites)).toContainText('Die Abfrage ist schon gestartet. Es ging keine weitere E-Mail raus.');
    await expect(nochmal).toHaveCount(0);
    await expect(zeile(zweites, 'Frist')).toContainText('noch 14 Tage');
    expect(planungsmailsAn('ahrens@schule.test') + planungsmailsAn('berger@schule.test')).toBe('');

    // Lehrkräfte landen im Schuljahr, für das geplant wird, nicht im laufenden; der Hinweis kommt von selbst.
    await anna.getByRole('link', { name: `Jahresplanung ${JAHR}` }).click();
    await expect(anna.getByRole('heading', { name: `Meine Einsatzwünsche ${JAHR}` })).toBeVisible();
    await anna.goto('/meine-wuensche?schritt=absenden');
    await anna.getByRole('button', { name: 'Absenden' }).click();
    await expect(anna.getByRole('status').filter({ hasText: 'Abgegeben am' })).toBeVisible();

    await leitung.reload();
    await expect(zeile(leitung, 'Abgaben')).toContainText(/1 von \d+ Lehrkräften haben abgegeben/);
    await leitung.getByRole('button', { name: 'Abgaben ansehen' }).click();
    await expect(leitung.getByRole('region', { name: 'Abgegeben' })).toContainText('AHR');
    await expect(leitung.getByRole('region', { name: 'Fehlen noch' })).toContainText('BER');
    await leitung.getByRole('button', { name: 'Schließen' }).click();

    // Die Erinnerung geht nur an die, die fehlen, und erst nach der Rückfrage.
    await leitung.getByRole('button', { name: 'An fehlende Abgaben erinnern' }).click();
    const erinnerung = leitung.getByRole('dialog', { name: 'An fehlende Abgaben erinnern' });
    await erinnerung.getByText('Testmodus: keine E-Mails senden').click();
    await erinnerung.getByRole('button', { name: 'Erinnern' }).click();
    expect(planungsmailsAn('berger@schule.test')).toBe('');
    await bestaetigen(leitung, /^E-Mail an \d+ Lehrkr(aft|äfte) senden\?$/, 'Senden');
    await expect(snackbar(leitung)).toContainText(/\d+ E-Mails? verschickt/);
    expect(planungsmailsAn('berger@schule.test')).toContain(`Erinnerung: Einsatzwünsche ${JAHR}`);
    expect(planungsmailsAn('berger@schule.test')).toContain('/meine-wuensche');
    expect(planungsmailsAn('ahrens@schule.test')).toBe('');

    // 3. Verteilen.
    await leitung.getByRole('link', { name: 'Cockpit öffnen' }).click();
    const zelle = leitung.getByRole('cell', { name: 'Deutsch, 5f1', exact: true });
    await leitung.getByRole('listitem', { name: /^BER,/ }).dragTo(zelle);
    await expect(zelle.getByRole('listitem', { name: 'BER, zugeteilt' })).toBeVisible();
    await leitung.getByRole('link', { name: 'Zurück zur Planung' }).click();
    await expect(zeile(leitung, 'Cockpit')).toContainText(/ 5 von [\d.]+ Stunden verteilt/);

    // 4. Abschließen: Erst nach dem Veröffentlichen sieht Bernd seine Klasse.
    await bernd.goto('/mein-unterricht');
    await expect(bernd.getByText('Die Planung ist noch nicht veröffentlicht')).toBeVisible();
    await bernd.goto('/');
    await expect(bernd.getByRole('link', { name: 'Mein Unterricht' })).toHaveCount(0);
    await leitung.getByRole('button', { name: 'Planung veröffentlichen' }).click();
    await bestaetigen(leitung, `Planung ${JAHR} veröffentlichen?`, 'Veröffentlichen');
    await expect(snackbar(leitung)).toHaveText(`Planung ${JAHR} veröffentlicht.`);
    expect(planungsmailsAn('ahrens@schule.test')).not.toContain('Ihr Unterricht');
    await expect(zeile(leitung, 'Veröffentlichen')).toContainText('sehen alle Lehrkräfte ihre Zuteilungen');
    await expect(zeile(leitung, 'Abfrage')).toContainText('Vor der Frist beendet');
    await bernd.getByRole('link', { name: 'Mein Unterricht' }).click();
    await expect(bernd.getByRole('heading', { name: 'Mein Unterricht' })).toBeVisible();
    await expect(bernd.getByText(`Schuljahr ${JAHR}`)).toBeVisible();
    await expect(bernd.getByRole('listitem').filter({ hasText: '5f1 · Deutsch' })).toContainText('5 Stunden');

    await leitung.getByRole('button', { name: 'Veröffentlichung zurücknehmen' }).click();
    await bestaetigen(leitung, 'Veröffentlichung zurücknehmen?', 'Zurücknehmen');
    await expect(zeile(leitung, 'Veröffentlichen')).toContainText('noch nicht');
    await bernd.reload();
    await expect(bernd.getByText('Die Planung ist noch nicht veröffentlicht')).toBeVisible();

    // Noch einmal, jetzt mit einer E-Mail an das Kollegium: Ihr Knopf führt zum eigenen Unterricht.
    await leitung.getByRole('button', { name: 'Planung veröffentlichen' }).click();
    await leitung.getByText('Das Kollegium per E-Mail benachrichtigen').click();
    await bestaetigen(leitung, `Planung ${JAHR} veröffentlichen?`, 'Veröffentlichen und senden');
    await expect(snackbar(leitung)).toContainText(/E-Mails verschickt/);
    expect(planungsmailsAn('berger@schule.test')).toContain(`Ihr Unterricht im Schuljahr ${JAHR}`);
    expect(planungsmailsAn('berger@schule.test')).toContain('/mein-unterricht');

    await leitung.getByRole('button', { name: 'Klassen fortschreiben' }).click();
    await leitung.getByRole('dialog', { name: `Klassen aus ${JAHR} fortschreiben` }).getByRole('button', { name: 'Fortschreiben' }).click();
    await expect(snackbar(leitung)).toContainText(new RegExp(`^${schuljahr(2)}: \\d+ Klassen angelegt, 1 Zuteilung übernommen`));
});

// Beim Wechsel blieben früher die Daten des alten Jahres stehen, neue Einträge gingen ins neue.
test('Das Cockpit lädt beim Wechsel des Schuljahres die Klassen dieses Jahres', async ({ browser }) => {
    const leitung = await person(browser, 'admin');
    const klassen = (jahr: string, zweig: string) =>
        apiPost(leitung, '/api/planung/klassen', { school_year: jahr, jahrgang: 8, zweig, anzahl: 1 }, 'PUT');
    await klassen(schuljahr(-1), 'H');
    await klassen(schuljahr(), 'R');
    await leitung.goto(`/dashboard/planung?ansicht=cockpit&jahr=${schuljahr()}`);
    const spalte = (name: string) => leitung.getByRole('columnheader', { name: new RegExp(`^${name}`) });
    const jahrgang = leitung.getByLabel('Jahrgang', { exact: true });
    await jahrgang.selectOption('8');
    await expect(spalte('8r1')).toBeVisible();
    await leitung.getByLabel('Schuljahr').selectOption(schuljahr(-1));
    await expect(jahrgang).toHaveValue('8'); // den gibt es auch dort, er bleibt
    await expect(spalte('8h1')).toBeVisible();
    await expect(spalte('8r1')).toHaveCount(0);
    await leitung.reload(); // Das Jahr steht in der Adresse, der Jahrgang nicht.
    await jahrgang.selectOption('8');
    await expect(spalte('8h1')).toBeVisible();
});

// Bis zum 24.12.2026 meinte die Zahl alle Klassen: Eine hinzuzufügen löschte die übrigen.
test('Klassen hinzufügen lässt stehen, was es schon gibt', async ({ browser }) => {
    const leitung = await person(browser, 'admin');
    const jahr = schuljahr(7); // ein eigenes: Die Tests teilen sich die Datenbank
    await apiPost(leitung, '/api/planung/klassen', { school_year: jahr, jahrgang: 5, zweig: 'G', anzahl: 2 }, 'PUT');
    await leitung.goto(`/dashboard/planung?ansicht=klassen&jahr=${jahr}`);
    const hinzufuegen = async (zweig: string, hinweis: string) => {
        await leitung.getByRole('button', { name: 'Klassen hinzufügen' }).click();
        const dialog = leitung.getByRole('dialog', { name: `Klassen für ${jahr} hinzufügen` });
        await dialog.getByRole('group', { name: 'Zweig' }).getByText(zweig).click();
        await expect(dialog.getByLabel('Neue Klassen')).toHaveAccessibleDescription(hinweis);
        await dialog.getByRole('button', { name: 'Hinzufügen' }).click();
        await expect(dialog).toHaveCount(0);
    };
    await hinzufuegen('Gymnasial', 'Es gibt schon 5g1, 5g2. Sie bleiben.');
    await expect(leitung.getByRole('button', { name: 'Jahrgang 5, Gymnasialzweig: 3 Klassen ändern' })).toContainText('5g1, 5g2, 5g3');
    await hinzufuegen('Haupt', 'Bisher gibt es hier keine Klassen.');
    await expect(leitung.getByRole('button', { name: 'Jahrgang 5, Hauptschulzweig: 1 Klasse ändern' })).toContainText('5h1');
});
