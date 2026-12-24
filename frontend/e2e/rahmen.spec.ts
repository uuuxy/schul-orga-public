// Der gemeinsame Rahmen: Lehrkräfte und Schulleitung haben dieselbe Navigation und dasselbe Konto-Menü,
// am Computer links, am Handy oben und unten.
import { expect, test } from '@playwright/test';
import { apiPost, kollegium, person } from './hilfen';

const GROESSEN = [{ width: 1400, height: 900 }, { width: 390, height: 844 }];

test('Das Konto-Menü zeigt, wer angemeldet ist, führt zu den eigenen Seiten und meldet ab', async ({ browser }) => {
    await kollegium(browser, 'mueller');
    for (const groesse of GROESSEN) {
        const lehrkraft = await person(browser, 'mueller', groesse);
        const konto = lehrkraft.getByRole('button', { name: 'Konto von mueller@schule.test' });
        await konto.click();
        const menue = lehrkraft.getByRole('menu', { name: 'Konto' });
        await expect(menue).toContainText('mueller@schule.test');
        await menue.getByRole('menuitem', { name: 'Meine Einsatzwünsche' }).click();
        await expect(lehrkraft).toHaveURL(/\/meine-wuensche/);

        await lehrkraft.goto('/');
        await konto.click();
        await menue.getByRole('menuitem', { name: 'Abmelden' }).click();
        await expect(lehrkraft).toHaveURL(/\/login$/);
        await lehrkraft.goto('/meine-antraege');
        await expect(lehrkraft).toHaveURL(/\/login\?redirect=/);
    }
});

test('Das gewählte Design gilt sofort und bleibt nach dem Neuladen', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    const dunkel = () => lehrkraft.evaluate(() => document.documentElement.classList.contains('dark'));
    expect(await dunkel()).toBe(false);
    await lehrkraft.getByRole('button', { name: /^Konto von/ }).click();
    await lehrkraft.getByRole('menuitemradio', { name: 'Dunkles Design' }).click();
    await expect.poll(dunkel).toBe(true);
    await lehrkraft.reload();
    await expect(lehrkraft.getByRole('heading', { name: 'Neuer Antrag' })).toBeVisible();
    expect(await dunkel()).toBe(true);
});

test('Auch die Schulleitung erreicht ihre eigenen Anträge, eine Lehrkraft nicht die Anträge aller', async ({ browser }) => {
    const schulleitung = await person(browser, 'admin');
    await schulleitung.getByRole('button', { name: /^Konto von/ }).click();
    await schulleitung.getByRole('menuitem', { name: 'Meine Anträge' }).click();
    await expect(schulleitung.getByRole('heading', { level: 1, name: 'Meine Anträge' })).toBeVisible();
    await expect(schulleitung.getByRole('navigation', { name: 'Hauptnavigation' }).getByRole('link', { name: 'Einstellungen' })).toBeVisible();

    const lehrkraft = await person(browser, 'mueller');
    await lehrkraft.goto('/dashboard');
    await expect(lehrkraft).toHaveURL((url) => url.pathname === '/');
    await expect(lehrkraft.getByRole('link', { name: 'Einstellungen' })).toHaveCount(0);
});

// Mitarbeiter bearbeiten Anträge, die Planung und die Einstellungen gehören der Administration. Die
// Navigation zeigte ihnen beides und führte auf eine Fehlerseite.
test('Mitarbeiter sehen nur, was sie dürfen, und Einsatzwünsche nur, wer im Kollegium steht', async ({ browser }) => {
    await apiPost(await person(browser, 'admin'), '/api/admin/roles', { email: 'sekretariat@schule.test', role: 'staff' });
    const sekretariat = await person(browser, 'sekretariat');
    const navigation = sekretariat.getByRole('navigation', { name: 'Hauptnavigation' });
    await expect(navigation.getByRole('link', { name: 'Kalender' })).toBeVisible();
    await expect(navigation.getByRole('link', { name: 'Planung' })).toHaveCount(0);
    await expect(navigation.getByRole('link', { name: 'Einstellungen' })).toHaveCount(0);
    await sekretariat.goto('/dashboard/einstellungen');
    await expect(sekretariat).toHaveURL((url) => url.pathname === '/dashboard');

    await sekretariat.getByRole('button', { name: /^Konto von/ }).click();
    const menue = sekretariat.getByRole('menu', { name: 'Konto' });
    await expect(menue.getByRole('menuitem', { name: 'Meine Anträge' })).toBeVisible();
    await expect(menue.getByRole('menuitem', { name: 'Meine Einsatzwünsche' })).toHaveCount(0);
});

test('Ist die Sitzung abgelaufen, geht es nach der Anmeldung dort weiter, wo man war', async ({ browser }) => {
    const lehrkraft = await person(browser, 'mueller');
    await lehrkraft.goto('/meine-antraege');
    await expect(lehrkraft.getByRole('heading', { level: 1, name: 'Meine Anträge' })).toBeVisible();
    await lehrkraft.context().clearCookies();
    await lehrkraft.reload();
    await expect(lehrkraft).toHaveURL(/\/login\?redirect=%2Fmeine-antraege/);
});
