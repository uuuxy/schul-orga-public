// Die Antragsformulare am Handy (390 Pixel wie ein iPhone): Jede Antragsart passt in die
// Breite, jede Feldreihe reicht bis an den rechten Rand ihrer Karte, keine Beschriftung ist
// abgeschnitten, und kein Feld klebt am nächsten. Anlass: „Klasse / Kurs“ der Tagesexkursion war
// 108 statt 284 Pixel breit, „Kosten“ 32 Pixel schmaler als die Nachbarfelder, die Feldpaare des
// Unterrichtsbesuchs standen ohne Abstand untereinander (docs/ERLEDIGT.md, Schritt 9).
import { expect, test } from '@playwright/test';
import { antragsart, antragsarten, handy } from './hilfen';

/** Misst die sichtbaren Felder: Kasten eines Feldes ist das Element, das Feld und Beschriftung enthält. */
function messen() {
    const textfeld = (e: Element | null) =>
        !!e && (e instanceof HTMLTextAreaElement || e instanceof HTMLSelectElement ||
            (e instanceof HTMLInputElement && !['checkbox', 'radio', 'file', 'hidden'].includes(e.type)));
    const sichtbar = (e: Element) => e.getBoundingClientRect().width > 0;
    const labels = [...document.querySelectorAll('label[for]')].filter(
        (l) => sichtbar(l) && textfeld(document.getElementById(l.getAttribute('for') ?? '')),
    ) as HTMLLabelElement[];

    const gequetscht: string[] = [];
    const karten = new Map<Element, { label: string; top: number; right: number }[]>();
    for (const l of labels) {
        const kasten = l.parentElement!.getBoundingClientRect();
        const karte = l.closest('form section') ?? document.body;
        const liste = karten.get(karte) ?? [];
        liste.push({ label: l.textContent!.trim(), top: Math.round(kasten.top), right: Math.round(kasten.right) });
        karten.set(karte, liste);
    }
    for (const felder of karten.values()) {
        const rand = Math.max(...felder.map((f) => f.right));
        for (const f of felder) {
            const reihe = felder.filter((g) => Math.abs(g.top - f.top) <= 4);
            if (rand - Math.max(...reihe.map((g) => g.right)) > 2) gequetscht.push(`${f.label} (${rand - f.right} px)`);
        }
    }
    const abgeschnitten = labels.filter((l) => l.scrollWidth > l.clientWidth + 1).map((l) => l.textContent!.trim());
    // Zwischen zwei Feldern übereinander liegen mindestens 16 Pixel (gap-4); beim Unterrichtsbesuch
    // klebten die Feldpaare mit 0 Pixeln aneinander.
    const kaesten = labels.map((l) => ({ label: l.textContent!.trim(), r: l.parentElement!.getBoundingClientRect() }));
    const klebt: string[] = [];
    for (const a of kaesten) {
        const darunter = kaesten
            .filter((b) => b.r.top >= a.r.bottom - 1 && b.r.left < a.r.right && b.r.right > a.r.left)
            .sort((x, y) => x.r.top - y.r.top)[0];
        const luft = darunter ? Math.round(darunter.r.top - a.r.bottom) : Infinity;
        if (luft < 16) klebt.push(`${a.label} / ${darunter!.label} (${luft} px)`);
    }
    return { ueberlauf: Math.max(0, document.documentElement.scrollWidth - innerWidth), gequetscht, abgeschnitten, klebt };
}

test('Jede Antragsart passt aufs Handy, kein Feld ist gequetscht, abgeschnitten oder klebt am nächsten', async ({ browser }) => {
    test.setTimeout(60_000);
    const seite = await handy(browser, 'mueller');
    const arten = await antragsarten(seite);
    expect(arten.length).toBeGreaterThan(5);

    for (const art of arten) {
        await antragsart(seite, art);
        // Weich, damit ein Lauf alle Antragsarten zeigt und nicht bei der ersten abbricht.
        expect.soft(await seite.evaluate(messen), art).toEqual({ ueberlauf: 0, gequetscht: [], abgeschnitten: [], klebt: [] });
    }
});
