// Gemeinsame Schritte der End-to-End-Tests. Gestartet werden sie über ../scripts/e2e.sh.
import { execFileSync } from 'node:child_process';
import { expect, test, type Browser, type BrowserContext, type Locator, type Page } from '@playwright/test';

/**
 * Meldet eine Person an. Der Testlauf hat DISABLE_AUTH gesetzt: Jedes Passwort gilt, die
 * Adresse ist <name>@schule.test, admin@schule.test hat die Admin-Rolle.
 */
export async function anmelden(page: Page, name: string): Promise<void> {
    await page.goto('/login');
    await page.locator('input:not([type=password])').first().fill(name);
    await page.locator('input[type=password]').fill('e2e');
    await page.keyboard.press('Enter');
    await page.waitForURL((url) => !url.pathname.startsWith('/login'));
}

let laufenderTest = '';
const offeneKontexte: BrowserContext[] = [];

/**
 * Ein eigener Browser-Kontext für den laufenden Test. Beginnt ein neuer Test, schließt er die
 * Kontexte des vorigen: Sonst hingen ihre Seiten weiter an der Live-Verbindung, luden bei jedem
 * Ereignis neu und bremsten die späteren Tests.
 */
async function kontext(browser: Browser, optionen: Parameters<Browser['newContext']>[0]): Promise<BrowserContext> {
    const testId = test.info().testId;
    if (testId !== laufenderTest) {
        await Promise.all(offeneKontexte.splice(0).map((k) => k.close().catch(() => undefined)));
        laufenderTest = testId;
    }
    const neu = await browser.newContext(optionen);
    offeneKontexte.push(neu);
    return neu;
}

const RECHNER = { width: 1400, height: 900 };

/** Eine Person mit eigenem Browser-Kontext, also mit eigenen Cookies wie auf einem eigenen Gerät. */
export async function person(browser: Browser, name: string, viewport = RECHNER): Promise<Page> {
    const page = await (await kontext(browser, { viewport, locale: 'de-DE', timezoneId: 'Europe/Berlin' })).newPage();
    await anmelden(page, name);
    return page;
}

/** Ein Handy wie ein iPhone (390 Pixel, Touch, ohne Maus), angemeldet, wenn ein Name kommt. */
export async function handy(browser: Browser, name?: string): Promise<Page> {
    const optionen = { viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true, locale: 'de-DE', timezoneId: 'Europe/Berlin' };
    const page = await (await kontext(browser, optionen)).newPage();
    if (name) await anmelden(page, name);
    return page;
}

/** Schreibt über die API, mit dem CSRF-Token aus dem Cookie, wie es das Frontend auch tut. Liefert die Antwort. */
export async function apiPost<T = unknown>(wer: Page | BrowserContext, pfad: string, daten: unknown, method = 'POST'): Promise<T> {
    const cookies = await ('context' in wer ? wer.context() : wer).cookies();
    const csrf = cookies.find((c) => c.name === 'csrf_token')?.value ?? '';
    const antwort = await wer.request.fetch(pfad, { method, data: daten, headers: { 'X-CSRF-Token': csrf } });
    expect(antwort.ok(), `${pfad}: ${antwort.status()} ${await antwort.text()}`).toBe(true);
    return (await antwort.json()) as T;
}

/**
 * Trägt Lehrkräfte ins Kollegium ein wie Einstellungen → Lehrkräfte, die ersten drei Buchstaben sind
 * das Kürzel: ahrens → AHR. Nur wer eines hat, gibt Einsatzwünsche ab und kommt in der Planung vor.
 */
export async function kollegium(browser: Browser, ...namen: string[]): Promise<void> {
    const verwaltung = await kontext(browser, {});
    await apiPost(verwaltung, '/api/auth/imap-login', { username: 'admin', password: 'e2e' });
    for (const name of namen) {
        await apiPost(verwaltung, '/api/admin/teachers', { email: `${name}@schule.test`, kuerzel: name.slice(0, 3).toUpperCase(), vorname: '', nachname: '' });
    }
}

/** Die Stellen, wie die Migration sie anlegt (Einstellungen → Abteilungen). */
const STELLEN = {
    Hausmeister: { id: 'role_hausmeister', name: 'Hausmeister', description: 'Gebäudemanagement', zur_kenntnis: false },
    Technik: { id: 'role_technik', name: 'Technik', description: 'IT & Veranstaltungstechnik', zur_kenntnis: false },
    Presse: { id: 'role_presse', name: 'Presse / Öffentlichkeit', description: 'Pressemitteilungen', zur_kenntnis: true },
} as const;

/**
 * Beteiligt eine Stelle am Antrag wie der Dialog „Stellen beteiligen“. Die Adresse gehört zur Stelle,
 * deshalb setzt der Helfer sie vorher wie unter Einstellungen → Abteilungen; die Tests laufen
 * nacheinander (workers: 1).
 */
export async function stelleBeteiligen(schulleitung: Page, antragId: number, stelle: keyof typeof STELLEN, adresse: string, vertretung = ''): Promise<void> {
    const s = STELLEN[stelle];
    await apiPost(schulleitung, '/api/admin/departments', { ...s, manager_email: adresse, vertretung_email: vertretung });
    await apiPost(schulleitung, `/api/tasks/${antragId}/approvals`, { stelle: s.id });
}

/**
 * Führt SQL in der Wegwerf-Datenbank aus (scripts/e2e.sh setzt E2E_DB_URL). Die Werte setzt psql ein:
 * :'name' für Text, :name für Zahlen.
 */
function datenbank(sql: string, werte: Record<string, string | number>): string {
    const variablen = Object.entries(werte).flatMap(([name, wert]) => ['-v', `${name}=${wert}`]);
    return execFileSync('psql', [process.env.E2E_DB_URL ?? '', '-qAt', '-v', 'ON_ERROR_STOP=1', ...variablen], { input: sql, encoding: 'utf8' });
}

/** Alle Mails an empfaenger zu einem Antrag aus der Mail-Warteschlange, die neueste zuerst. */
export function mailsAn(antrag: number, empfaenger: string): string {
    return datenbank("SELECT body FROM mail_queue WHERE task_id = :antrag AND recipient = :'empfaenger' ORDER BY id DESC", { antrag, empfaenger });
}

/** Viele genehmigte Anträge auf einmal, `titel 1` bis `titel n`, ohne Mails und ohne Verlauf. */
export function vieleAntraege(titel: string, anzahl: number): void {
    datenbank(`INSERT INTO tasks (title, requestor_email, category, class, status, due_date)
        SELECT :'titel' || ' ' || n, 'mueller@schule.test', 'Sonstiges', '7G', 'Approved', CURRENT_DATE + 900 + n
        FROM generate_series(1, :anzahl) n`, { titel, anzahl });
}

/** Der Mailserver kennt die Adresse nicht: So steht die Mail danach in der Warteschlange (worker/mail_worker.go). */
export function mailserverLehntAb(antrag: number, empfaenger: string): void {
    datenbank("UPDATE mail_queue SET status = 'FAILED_PERMANENT' WHERE task_id = :antrag AND recipient = :'empfaenger'", { antrag, empfaenger });
}

/** Das Versandkonto geht nicht: So viele Mails mit diesem Betreff liegen seit zwei Stunden, der letzte Versuch war eben. */
export function mailsBleibenLiegen(betreff: string, anzahl: number): void {
    datenbank(`INSERT INTO mail_queue (recipient, subject, body, text, status, retries, created_at, updated_at, next_attempt_at)
        SELECT 'mueller@schule.test', :'betreff', 'x', 'x', 'FAILED', 5, NOW() - INTERVAL '2 hours', NOW() + INTERVAL '1 hour', NOW() + INTERVAL '1 day'
        FROM generate_series(1, :anzahl)`, { betreff, anzahl });
}

/** Jetzt gehen sie hinaus. */
export function mailsGehenHinaus(betreff: string): void {
    datenbank("UPDATE mail_queue SET status = 'SENT', updated_at = NOW() WHERE subject = :'betreff'", { betreff });
}

/**
 * Der Link aus einer Mail, wie ihn der Empfänger im Postfach fände: aus der Anfrage an eine Stelle
 * (approval) oder aus der Eingangsbestätigung an die Lehrkraft (status). Mails gehen im
 * Hintergrund raus, deshalb wird gewartet.
 */
export async function linkAusMail(antragId: number, empfaenger: string, art: 'approval' | 'status' = 'approval'): Promise<string> {
    const muster = new RegExp(`/${art}/[A-Za-z0-9_-]+`);
    let pfad = '';
    await expect
        .poll(() => {
            pfad = mailsAn(antragId, empfaenger).match(muster)?.[0] ?? '';
            return pfad;
        }, { message: `Mail an ${empfaenger} zu Antrag ${antragId} mit Link /${art}/` })
        .not.toBe('');
    return pfad;
}

/** Betreff und Text der Planungsmails (Einladung, Erinnerung) an eine Adresse; sie hängen an keinem Antrag. */
export function planungsmailsAn(empfaenger: string): string {
    return datenbank("SELECT subject, body FROM mail_queue WHERE task_id IS NULL AND recipient = :'empfaenger' ORDER BY id DESC", { empfaenger });
}

/** Die Stelle öffnet den Link aus ihrer Mail, ohne Anmeldung. */
export async function stelleOeffnet(browser: Browser, pfad: string): Promise<Page> {
    const page = await (await kontext(browser, { locale: 'de-DE', timezoneId: 'Europe/Berlin' })).newPage();
    await page.goto(pfad);
    return page;
}

/** Die Stelle antwortet auf ihrer Seite oder in ihrer Karte: zustimmen (Kommentar freiwillig) oder Einwand mit Begründung. */
export async function stelleAntwortet(ort: Page | Locator, antwort: 'Zustimmen' | 'Einwand', text = ''): Promise<void> {
    const bereich = ort.getByRole('region', { name: 'Ihre Antwort' });
    await bereich.getByRole('button', { name: antwort, exact: true }).click();
    if (text) await bereich.getByRole('textbox').fill(text);
    await bereich.getByRole('button', { name: antwort === 'Zustimmen' ? 'Zustimmen' : 'Einwand senden', exact: true }).click();
    await expect(bereich).toContainText(antwort === 'Zustimmen' ? 'Sie haben zugestimmt' : 'Sie haben einen Einwand erhoben');
}

/** Wählt auf „Neuer Antrag“ die Antragsart; danach steht ihr Formular da. */
export async function antragsart(page: Page, art: string): Promise<void> {
    await page.goto('/');
    await page.getByRole('list', { name: 'Antragsarten' }).getByRole('link', { name: art, exact: true }).click();
    await expect(page.getByRole('heading', { level: 1, name: art })).toBeVisible();
}

/** Alle Antragsarten, die „Neuer Antrag“ anbietet. */
export async function antragsarten(page: Page): Promise<string[]> {
    await page.goto('/');
    const links = page.getByRole('list', { name: 'Antragsarten' }).getByRole('link');
    await expect(links.first()).toBeVisible();
    return Promise.all((await links.all()).map(async (l) => (await l.getAttribute('aria-label')) ?? ''));
}

/** Schickt das Antragsformular ab. */
export async function abschicken(page: Page): Promise<void> {
    await page.getByRole('button', { name: 'Antrag abschicken' }).click();
}

/**
 * Eine Raumänderung, wie das Formular sie schickt, mit allen Pflichtfeldern: Bearbeiten öffnet sie
 * im Formular. Der Titel folgt aus dem Raum. anhaenge: Nummern hochgeladener Dateien.
 */
export async function raumaenderung(lehrkraft: Page, raum: string, anhaenge: number[] = []): Promise<number> {
    const { id } = await apiPost<{ id: number }>(lehrkraft, '/api/tasks', {
        title: `Raumänderung: ${raum}`, description: '', category: 'Raumänderung', class: '7G',
        due_date: `${inTagen(30)}T00:00:00Z`, attachments: anhaenge.map((a) => ({ id: a })),
        details: JSON.stringify({
            is_single_hour: true, single_hour: '3', start_hour: '', end_hour: '',
            new_room_type: 'Klassenraum', new_room_name: raum, reason: 'Beamer defekt',
        }),
    });
    return id;
}

/** Lädt eine kleine PDF-Datei hoch wie das Formular; liefert ihre Nummer. */
export async function pdfHochladen(page: Page, name: string): Promise<number> {
    const csrf = (await page.context().cookies()).find((c) => c.name === 'csrf_token')?.value ?? '';
    const antwort = await page.request.post('/api/attachments/upload', {
        headers: { 'X-CSRF-Token': csrf },
        multipart: { file: { name, mimeType: 'application/pdf', buffer: Buffer.from('%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%EOF\n') } },
    });
    expect(antwort.ok(), `Hochladen: ${antwort.status()} ${await antwort.text()}`).toBe(true);
    return ((await antwort.json()) as { id: number }).id;
}

/** Ein Datum in n Tagen als JJJJ-MM-TT, wie ein <input type="date"> es erwartet. */
export function inTagen(n: number): string {
    const d = new Date();
    d.setDate(d.getDate() + n);
    return d.toISOString().slice(0, 10);
}

/** Ein Name, den es in diesem Lauf nur einmal gibt. */
export function einmalig(wort: string): string {
    return `${wort} ${Date.now().toString(36)}`;
}

/** Die Snackbar (M3): genau eine Meldung, unten. */
export function snackbar(page: Page) {
    return page.locator('[aria-live="polite"] .bg-inverse-surface').last();
}

/** Das Schuljahr, das n Jahre nach dem laufenden beginnt, etwa „26/27“; es wechselt am 1. August. */
export function schuljahr(n = 0): string {
    const heute = new Date();
    const beginn = heute.getFullYear() - (heute.getMonth() < 7 ? 1 : 0) + n;
    return `${String(beginn % 100).padStart(2, '0')}/${String((beginn + 1) % 100).padStart(2, '0')}`;
}

/**
 * Als Schulleitung: im laufenden Schuljahr die Klasse 5f1 anlegen und die Abfrage laufen lassen, ohne
 * E-Mails, dann die Planungsseite öffnen. Den Weg über die Seite prüft planung-ablauf.spec.ts.
 */
export async function abfrageLaeuft(schulleitung: Page): Promise<void> {
    const school_year = schuljahr();
    await apiPost(schulleitung, '/api/planung/klassen', { school_year, jahrgang: 5, zweig: 'F', anzahl: 1 }, 'PUT');
    // Eine Frist öffnet die Abfrage auch dann, wenn ein anderer Test sie schon gestartet hat.
    await apiPost(schulleitung, '/api/planung/abfrage', { school_year, frist: inTagen(21) }, 'PUT');
    await schulleitung.goto(`/dashboard/planung?jahr=${school_year}`);
}

/** Assistent „Meine Einsatzwünsche“: ein Fach zu den eigenen Fächern nehmen, weiter zu den Wünschen. */
export async function fachHinzufuegen(page: Page, fach: string, zelle: string): Promise<void> {
    await page.goto('/meine-wuensche?schritt=weiterfuehren');
    const auswahl = page.getByRole('combobox', { name: 'Fach hinzufügen' });
    const wert = await auswahl.locator('option', { hasText: `${fach} (` }).first().getAttribute('value');
    // Erst weiter, wenn es gespeichert ist: Der nächste Seitenaufruf bräche das Speichern sonst ab.
    await Promise.all([
        page.waitForResponse((r) => r.url().endsWith('/planung/meine/faecher') && r.request().method() === 'PUT' && r.ok()),
        auswahl.selectOption(wert!),
    ]);
    await page.getByRole('button', { name: 'Weiter' }).click();
    await expect(page.getByRole('cell', { name: zelle, exact: true })).toBeVisible();
}
