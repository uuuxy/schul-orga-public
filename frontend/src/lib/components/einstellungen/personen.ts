/**
 * personen.ts – die Personen unter Einstellungen → Rollen & Rechte: wer mehr darf als eine
 * Lehrkraft. Mitarbeiter sehen alle Anträge und entscheiden sie (domain.IstSchulleitung),
 * Administratoren machen dazu die Planung und die Einstellungen. Lehrkräfte stehen nicht in der Liste; wer
 * seine Rechte verliert, wird wieder Lehrkraft (Rolle „teacher“).
 */
import { ROLES } from '#lib/constants/roles.ts';

export const SONDERROLLEN = [
    { value: ROLES.STAFF, label: 'Mitarbeiter' },
    { value: ROLES.ADMIN, label: 'Administrator' },
] as const;

export type Sonderrolle = (typeof SONDERROLLEN)[number]['value'];

export interface Person {
    adresse: string;
    rolle: Sonderrolle;
}

function istSonderrolle(rolle: string): rolle is Sonderrolle {
    return SONDERROLLEN.some((r) => r.value === rolle);
}

/** Die Personen mit einer Sonderrolle, nach Adresse sortiert. */
export function personen(rollen: Record<string, string>): Person[] {
    return Object.entries(rollen)
        .flatMap(([adresse, rolle]) => (istSonderrolle(rolle) ? [{ adresse, rolle }] : []))
        .sort((a, b) => a.adresse.localeCompare(b.adresse, 'de'));
}

export function rollenName(rolle: Sonderrolle): string {
    return SONDERROLLEN.find((r) => r.value === rolle)?.label ?? rolle;
}

/** Bis zu zwei Buchstaben aus dem Teil vor dem @: „anna.berg@…“ wird „AB“, „admin@…“ wird „A“. */
export function initialen(adresse: string): string {
    return adresse
        .split('@')[0]
        .split(/[._-]/)
        .filter(Boolean)
        .slice(0, 2)
        .map((teil) => teil[0])
        .join('')
        .toUpperCase();
}

const AVATARFARBEN = [
    'bg-primary-container text-on-primary-container',
    'bg-secondary-container text-on-secondary-container',
    'bg-tertiary-container text-on-tertiary-container',
];

/** Eine der drei Containerfarben, für dieselbe Adresse immer dieselbe. */
export function avatarFarbe(adresse: string): string {
    let summe = 0;
    for (const zeichen of adresse) summe += zeichen.charCodeAt(0);
    return AVATARFARBEN[summe % AVATARFARBEN.length];
}
