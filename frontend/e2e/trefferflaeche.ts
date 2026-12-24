// Messhilfe für e2e/tippflaechen.spec.ts: Gehören die 48 × 48 Pixel um die Mitte eines
// Bedienelements ihm?
//
// Das zeigt nur der Browser: Ein Nachbar, ein abschneidender Container oder eine Leiste darüber
// nimmt einem Element einen Streifen, ohne dass sich an seiner Klasse etwas ändert. Deshalb fragt
// die Messung an neun Punkten der Fläche document.elementFromPoint (Muster aus dem Projekt
// Bibliothek, e2e/trefferflaeche.js). Ein Pseudo-Element zählt zu seinem Element, so wie der
// Finger es trifft; die Rundung eines Elements nimmt ihm dagegen die Ecken. Punkte außerhalb des
// Fensters zählen nicht: Dort trifft auch niemand.

export interface Fund {
    /** Beschriftung, wie ein Screenreader sie nennt, sonst der Text. */
    name: string;
    /** Größe des sichtbaren Elements in Pixel. */
    groesse: string;
    /** Die Punkte der Fläche, die nicht dem Element gehören, und was dort liegt. */
    fremd: string[];
}

export interface Messung {
    /** Wie viele Bedienelemente gemessen wurden (Selbstschutz gegen eine leere Seite). */
    gemessen: number;
    funde: Fund[];
}

/**
 * Läuft im Browser (page.evaluate) und kommt deshalb ohne Import aus. bereich: nur die Elemente
 * darin (ein offenes Menü, ein Dialog), weil die Seite dahinter verdeckt ist. nurZaehlen: ohne
 * Abtasten und ohne Rollen, zum Warten auf eine ruhige Seite.
 */
export function tippflaechenMessen({ ziel, bereich, nurZaehlen }: { ziel: number; bereich?: string; nurZaehlen?: boolean }): Messung {
    const BEDIENBAR = [
        'a[href]', 'button', 'input:not([type="hidden"])', 'select', 'textarea', 'summary',
        'label:has(input)', '[role="button"]', '[role="checkbox"]', '[role="radio"]', '[role="switch"]',
        '[role="tab"]', '[role="link"]', '[role="menuitem"]', '[role="menuitemradio"]', '[role="option"]',
    ].join(', ');
    const sichtbar = (el: Element) => {
        const r = el.getBoundingClientRect();
        return r.width >= 4 && r.height >= 4 && el.checkVisibility({ visibilityProperty: true, opacityProperty: true });
    };
    const name = (el: Element) =>
        el.getAttribute('aria-label') || el.getAttribute('title') ||
        (el.textContent ?? '').trim().replace(/\s+/g, ' ').slice(0, 50) ||
        el.getAttribute('placeholder') || el.id || el.tagName.toLowerCase();
    const beschriftungen = (el: Element) => ('labels' in el ? [...((el as HTMLInputElement).labels ?? [])] : []);
    /** Der Treffer gehört dem Element, seinem Inhalt, seiner Beschriftung oder dem Feld seiner Beschriftung. */
    const gehoert = (el: Element, treffer: Element | null) => {
        if (!treffer) return false;
        if (treffer === el || el.contains(treffer)) return true;
        if (beschriftungen(el).some((l) => l === treffer || l.contains(treffer))) return true;
        return el instanceof HTMLLabelElement && !!el.control && (el.control === treffer || el.control.contains(treffer));
    };
    /** Ein Link im laufenden Satz: Ihn begrenzt die Zeilenhöhe des Textes (WCAG 2.5.8, Ausnahme „Inline“). */
    const imSatz = (el: Element) =>
        getComputedStyle(el).display === 'inline' &&
        [...(el.parentElement?.childNodes ?? [])].some((n) => n !== el && n.nodeType === Node.TEXT_NODE && (n.textContent ?? '').trim() !== '');
    const PUNKTE = [
        [0, 0, 'Mitte'], [-1, -1, 'links oben'], [0, -1, 'oben'], [1, -1, 'rechts oben'], [-1, 0, 'links'],
        [1, 0, 'rechts'], [-1, 1, 'links unten'], [0, 1, 'unten'], [1, 1, 'rechts unten'],
    ] as const;

    const zaehlt = (el: Element) => {
        if (!sichtbar(el) || imSatz(el)) return false;
        // Eine Beschriftung zählt nur für ein unsichtbares Feld (Häkchen, Chip), sonst misst das Feld.
        if (el instanceof HTMLLabelElement) return !el.control || !sichtbar(el.control);
        // Ein Element im Element (Symbol im Knopf) gehört zu dessen Fläche.
        return !el.parentElement?.closest('button, a[href], [role="button"], [role="option"], [role^="menuitem"], [role="tab"]');
    };
    /** Was an einem Punkt liegt, wenn nicht das Element selbst; null, wenn der Punkt ihm gehört oder außerhalb liegt. */
    const fremdAn = (el: Element, x: number, y: number) => {
        if (x < 0 || y < 0 || x >= innerWidth || y >= innerHeight) return null;
        const treffer = document.elementFromPoint(x, y);
        if (gehoert(el, treffer)) return null;
        const nachbar = treffer?.closest(BEDIENBAR);
        return nachbar ? `„${name(nachbar)}“` : 'leer';
    };

    const wurzel = bereich ? document.querySelector(bereich) : document;
    if (!wurzel) throw new Error(`Bereich ${bereich} fehlt`);
    const elemente = [...wurzel.querySelectorAll(BEDIENBAR)].filter(zaehlt);
    const funde: Fund[] = [];
    if (nurZaehlen) return { gemessen: elemente.length, funde };
    for (const el of elemente) {
        el.scrollIntoView({ block: 'center', inline: 'nearest', behavior: 'instant' });
        const r = el.getBoundingClientRect();
        const fremd = PUNKTE.flatMap(([dx, dy, wo]) => {
            const was = fremdAn(el, r.left + r.width / 2 + dx * (ziel / 2 - 1), r.top + r.height / 2 + dy * (ziel / 2 - 1));
            return was ? [`${wo}: ${was}`] : [];
        });
        if (fremd.length > 0) funde.push({ name: name(el), groesse: `${Math.round(r.width)}×${Math.round(r.height)}`, fremd });
    }
    return { gemessen: elemente.length, funde };
}
