// Jede Antragsart einmal ganz: Die Lehrkraft füllt das echte Formular aus, die Schulleitung liest im
// Antrag genau das, was dort stand, und genehmigt; danach steht es so auch bei der Lehrkraft.
import { expect, test, type Page } from '@playwright/test';
import { abschicken, antragsart, einmalig, inTagen, person } from './hilfen';

interface Fall {
    art: string;
    ausfuellen: (seite: Page, wort: string) => Promise<void>;
    /** Der Titel in der Liste der Schulleitung. */
    titel: (wort: string) => string;
    /** Klasse, wie sie im Kopf des Antrags steht. */
    klasse?: string;
    /** Was im Antrag zu lesen ist, in dieser Reihenfolge. */
    angaben: (wort: string) => [string, string][];
}

const waehlen = (seite: Page, frage: string, antwort: string) =>
    seite.getByRole('group', { name: frage }).getByRole('button', { name: antwort, exact: true }).click();
/** Angehakt wird über die Beschriftung, wie mit dem Finger. */
const ankreuzen = (seite: Page, text: string | RegExp) => seite.locator('label', { hasText: text }).click();

const FAELLE: Fall[] = [
    {
        art: 'Tagesexkursion',
        ausfuellen: async (seite, wort) => {
            await seite.getByLabel('Klasse / Kurs').fill('7G');
            await seite.getByLabel('Schulstunden').fill('1-6');
            await seite.getByLabel('Begleitpersonen').fill('Frau Berg');
            await seite.getByLabel('Zielort').fill(wort);
            await seite.getByLabel('Verkehrsmittel').fill('Bahn');
            await seite.getByLabel('Kosten').fill('12,50');
            await seite.getByLabel('Pädagogisches Ziel').fill('Kunst & Musik erleben');
            await seite.getByLabel('Hinweise').fill('Material liegt im Fach');
            await ankreuzen(seite, 'Nötige Qualifikationen');
            await ankreuzen(seite, 'Klassenarbeitsplan');
        },
        titel: (wort) => `Tagesexkursion: ${wort}`,
        klasse: '7G',
        angaben: (wort) => [
            ['Zielort', wort],
            ['Zeit', '1.–6. Stunde, 08:00–13:15 Uhr'],
            ['Verkehrsmittel', 'Bahn'],
            ['Kosten', '12,50 €'],
            ['Begleitpersonen', 'Frau Berg'],
            ['Pädagogisches Ziel', 'Kunst & Musik erleben'],
            ['Hinweise', 'Material liegt im Fach'],
        ],
    },
    {
        art: 'Veranstaltung',
        ausfuellen: async (seite, wort) => {
            await seite.getByLabel('Titel').fill(wort);
            await seite.getByLabel(/^Von/).fill('18:00');
            await seite.getByLabel(/^Bis/).fill('20:30');
            await seite.getByLabel('Mitwirkende').fill('MÜL, MEI');
            await ankreuzen(seite, 'Presse informieren');
            await waehlen(seite, 'Wo findet sie statt?', 'Aula');
            await seite.getByLabel('Stühle').fill('80');
            await seite.getByLabel('Mikrofone').fill('2');
            await seite.getByRole('button', { name: 'Beamer' }).click();
        },
        titel: (wort) => wort,
        klasse: 'ganze Schule',
        angaben: () => [
            ['Ort', 'Aula'],
            ['Zeit', '18:00–20:30 Uhr'],
            ['Mitwirkende', 'MÜL, MEI'],
            ['Presse', 'soll informiert werden'],
            ['Ausstattung', '80 Stühle, 2 Mikrofone, Beamer'],
        ],
    },
    {
        art: 'Raumänderung',
        ausfuellen: async (seite, wort) => {
            await seite.getByLabel('Klasse / Kurs').fill('5a');
            await seite.getByLabel('In der Stunde').fill('3');
            await waehlen(seite, 'Was für ein Raum soll es sein?', 'Fachraum');
            await seite.getByLabel('Wunschraum').fill(wort);
            await seite.getByLabel('Grund').fill('Beamer defekt');
        },
        titel: (wort) => `Raumänderung: ${wort}`,
        klasse: '5a',
        angaben: (wort) => [['Zeit', '3. Stunde'], ['Neuer Raum', `${wort} (Fachraum)`], ['Grund', 'Beamer defekt']],
    },
    {
        art: 'Mitteilung an die Planung',
        ausfuellen: async (seite, wort) => {
            await waehlen(seite, 'Ihre Bitte', 'Bitte keine Vertretung');
            await seite.getByLabel('Grund').fill(wort);
            await seite.getByLabel('In der Stunde').fill('4');
        },
        titel: () => 'Keine Vertretung: 4. Stunde',
        angaben: (wort) => [['Bitte', 'keine Vertretung'], ['Zeit', '4. Stunde'], ['Grund', wort]],
    },
    {
        art: 'Unterrichtsbesuch',
        ausfuellen: async (seite, wort) => {
            await waehlen(seite, 'Anlass', 'Staatsexamen');
            await seite.getByLabel('Name der LiV').fill(wort);
            await seite.getByLabel('Klasse / Kurs').fill('8R');
            await seite.getByLabel('Unterrichtsstunde').fill('3');
            await seite.getByLabel('Unterrichtsraum').fill('R203');
            await seite.getByLabel('Mentorin oder Mentor').fill('Frau Berg');
            await seite.getByLabel('Stunden der Mentorin').fill('3-4');
            await seite.getByLabel('Besprechungsraum').fill('R101');
            await seite.getByLabel('Besprechung in Stunde').fill('5');
            await ankreuzen(seite, 'betroffene Klassen');
            await ankreuzen(seite, 'Kolleginnen und Kollegen sind von mir');
        },
        titel: (wort) => `Staatsexamen: ${wort}`,
        klasse: '8R',
        angaben: (wort) => [
            ['Anlass', 'Staatsexamen, regulärer Unterricht'],
            ['LiV', wort],
            ['Zeit', '3. Stunde'],
            ['Unterrichtsraum', 'R203'],
            ['Mentorin oder Mentor', 'Frau Berg (3.–4. Stunde)'],
            ['Besprechung', 'R101 (5. Stunde)'],
        ],
    },
    {
        art: 'Weihnachtsfeier',
        ausfuellen: async (seite, wort) => {
            await seite.getByLabel('Klasse / Kurs').fill('6c');
            await seite.getByRole('button', { name: 'Von–bis' }).click();
            await seite.getByLabel('Von Stunde').fill('3');
            await seite.getByLabel('Bis Stunde').fill('5');
            await seite.getByLabel('Raum').fill(wort);
        },
        titel: () => 'Weihnachtsfeier',
        klasse: '6c',
        angaben: (wort) => [['Zeit', '3.–5. Stunde'], ['Raum', wort]],
    },
    ...['Sonstiges', 'Unterrichtsgang'].map((art): Fall => ({
        art,
        ausfuellen: async (seite, wort) => {
            await seite.getByLabel('Titel').fill(wort);
            await seite.getByLabel('Klasse / Kurs').fill('5a, 6b');
            await seite.getByLabel('Beschreibung').fill('Lesung in der Bücherei,\n2. bis 4. Stunde');
        },
        titel: (wort) => wort,
        klasse: '5a, 6b',
        angaben: () => [['Beschreibung', 'Lesung in der Bücherei,\n2. bis 4. Stunde']],
    })),
];

/** Beschriftung und Wert aller Angaben in einem Bereich der Seite, ohne den Kopf (dort Symbole). */
const angabenIn = (bereich: ReturnType<Page['getByRole']>) =>
    bereich.locator('dt').filter({ hasText: /\S/ }).evaluateAll((alle) =>
        alle.map((dt) => [dt.textContent?.trim(), dt.nextElementSibling?.textContent?.trim()])
    );

for (const { art, ausfuellen, titel, klasse, angaben } of FAELLE) {
    test(`${art}: Was im Formular steht, kommt an, bei der Schulleitung und bei der Lehrkraft selbst`, async ({ browser }) => {
        const lehrkraft = await person(browser, 'mueller');
        const wort = einmalig('Wort');
        await antragsart(lehrkraft, art);
        await lehrkraft.getByLabel('Datum').fill(inTagen(30));
        await ausfuellen(lehrkraft, wort);
        await abschicken(lehrkraft);
        await expect(lehrkraft.getByRole('heading', { name: 'Antrag eingereicht' })).toBeVisible();

        const [antrag] = (await (await lehrkraft.request.get('/api/tasks/mine')).json()) as { id: number; title: string }[];
        expect(antrag.title).toBe(titel(wort));

        const leitung = await person(browser, 'admin');
        await leitung.goto(`/dashboard?antrag=${antrag.id}`);
        const detail = leitung.getByRole('region', { name: 'Gewählter Antrag' });
        await expect(detail.getByRole('heading', { name: titel(wort) })).toBeVisible();
        expect(await angabenIn(detail)).toEqual(angaben(wort));
        if (klasse) await expect(detail.getByText(klasse).first()).toBeVisible();
        await detail.getByRole('button', { name: 'Genehmigen' }).click();
        await leitung.getByRole('dialog').getByRole('button', { name: 'Genehmigen' }).click();
        await expect(leitung.getByRole('dialog')).toHaveCount(0);

        await lehrkraft.goto('/meine-antraege');
        const zeile = lehrkraft.getByRole('listitem').filter({ hasText: titel(wort) }).first();
        await expect(zeile).toContainText('Genehmigt');
        await zeile.getByText('Angaben').click();
        expect(await angabenIn(zeile)).toEqual(angaben(wort));
    });
}
