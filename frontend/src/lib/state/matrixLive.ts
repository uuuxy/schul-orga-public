/**
 * matrixLive.ts – hält die Planungsmatrix live auf dem Stand: Neue Wünsche und Zuteilungen
 * erscheinen gleich bei allen, die sie offen haben. Zuteilungen schickt der Server nur ans
 * Cockpit; Lehrkräfte sehen sie erst nach der Veröffentlichung.
 */
import { live, neuLadenBei } from '#lib/api/live.svelte.ts';
import type { Wish, Zuteilung } from '#lib/models/api.gen.ts';
import { eingefuegt, ohne } from './eintraege';
import { matrixState } from './matrixState.svelte';
import { uiState } from './uiState.svelte';

/** Was in dieser Zeit ankommt, zeigt die Matrix auf einmal: Kurz vor der Frist kommt vieles zugleich. */
const BUENDEL_MS = 200;

const diesesJahr = (e: { school_year: string }) => e.school_year === uiState.schoolYear;

/** Gibt die Abmeldung zurück, passend für onMount. */
export function matrixLive(): () => void {
    let buendel: (() => void)[] = [];
    let uhr: ReturnType<typeof setTimeout> | undefined;
    const zeigen = () => {
        for (const schritt of buendel) matrixState.einarbeiten(schritt);
        buendel = [];
        uhr = undefined;
    };
    const abmelden = [
        neuLadenBei(['klassen', 'zuteilungen'], () => matrixState.laden()),
        live.hoeren((art, inhalt) => {
            buendel.push(() => aendern(art, inhalt));
            uhr ??= setTimeout(zeigen, BUENDEL_MS);
        }),
        () => clearTimeout(uhr),
    ];
    return () => abmelden.forEach((ab) => ab());
}

function aendern(art: string, inhalt: unknown): void {
    switch (art) {
        case 'wunsch':
            if (diesesJahr(inhalt as Wish)) matrixState.wuensche = eingefuegt(matrixState.wuensche, inhalt as Wish);
            return;
        case 'wunsch_geloescht':
            matrixState.wuensche = ohne(matrixState.wuensche, (inhalt as Wish).id);
            return;
        case 'zuteilung':
            if (diesesJahr(inhalt as Zuteilung)) matrixState.zuteilungen = eingefuegt(matrixState.zuteilungen, inhalt as Zuteilung);
            return;
        case 'zuteilung_geloescht':
            matrixState.zuteilungen = ohne(matrixState.zuteilungen, (inhalt as Zuteilung).id);
    }
}
