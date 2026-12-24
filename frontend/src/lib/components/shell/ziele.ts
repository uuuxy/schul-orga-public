/**
 * ziele.ts – wohin die Hauptnavigation führt. Die Schulleitung hat feste Ziele, ihre eigenen Seiten
 * stehen im Konto-Menü. Lehrkräfte und Stellen haben die eigenen Seiten als Ziele, und nur die, die
 * sie betreffen.
 */
import type { IconName } from '#lib/components/ui/iconNamen.ts';

export interface Ziel {
    href: string;
    label: string;
    /** Kürzer für die Leiste am Handy. */
    kurz?: string;
    icon: IconName;
    /** Plakette am Symbol und was sie zählt, für Screenreader. */
    zahl?: number;
    zahlText?: string;
}

/** Wovon abhängt, welche eigenen Seiten jemand hat. */
export interface Eigenes {
    beteiligt: boolean;
    gefragt: number;
    zweigleitung: boolean;
    /** Gehört zum Kollegium, und eine Planung ist veröffentlicht. */
    unterricht: boolean;
}

const NEUER_ANTRAG: Ziel = { href: '/', label: 'Neuer Antrag', kurz: 'Neu', icon: 'edit_square' };

/** Planung und Einstellungen gehören Administratoren; Mitarbeiter bearbeiten nur Anträge. */
export function zieleSchulleitung(zurEntscheidung: number, admin: boolean): Ziel[] {
    const ziele: (Ziel | false)[] = [
        { href: '/dashboard', label: 'Anträge', icon: 'inbox', zahl: zurEntscheidung, zahlText: 'zur Entscheidung' },
        { href: '/dashboard/kalender', label: 'Kalender', icon: 'calendar_month' },
        admin && { href: '/dashboard/planung', label: 'Planung', icon: 'table_chart' },
        NEUER_ANTRAG,
        admin && { href: '/dashboard/einstellungen', label: 'Einstellungen', icon: 'settings' },
    ];
    return ziele.filter((z) => z !== false);
}

/** Die eigenen Seiten außer „Neuer Antrag“. */
export function eigeneSeiten(eigenes: Eigenes): Ziel[] {
    const seiten: (Ziel | false)[] = [
        { href: '/meine-antraege', label: 'Meine Anträge', kurz: 'Anträge', icon: 'list_alt' },
        eigenes.beteiligt && {
            href: '/meine-freigaben', label: 'Meine Freigaben', kurz: 'Freigaben', icon: 'approval_delegation',
            zahl: eigenes.gefragt, zahlText: 'warten auf Ihre Antwort',
        },
        eigenes.zweigleitung && { href: '/mein-zweig', label: 'Mein Zweig', kurz: 'Zweig', icon: 'account_tree' },
        eigenes.unterricht && { href: '/mein-unterricht', label: 'Mein Unterricht', kurz: 'Unterricht', icon: 'schedule' },
    ];
    return seiten.filter((s) => s !== false);
}

export const zieleLehrkraft = (eigenes: Eigenes): Ziel[] => [NEUER_ANTRAG, ...eigeneSeiten(eigenes)];

/** Die Startseiten nur genau, alle anderen Ziele samt ihren Unterseiten. */
export function istAktiv(ziel: Ziel, pfad: string): boolean {
    const hier = pfad.replace(/\/$/, '') || '/';
    return ziel.href === '/' || ziel.href === '/dashboard' ? hier === ziel.href : hier.startsWith(ziel.href);
}

/** „Anträge, 3 zur Entscheidung“ */
export const vorgelesen = (ziel: Ziel): string => (ziel.zahl ? `${ziel.label}, ${ziel.zahl} ${ziel.zahlText}` : ziel.label);
