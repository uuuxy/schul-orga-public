/** lehrkraft.ts – wie eine Lehrkraft heißt und ob sie zu einer Suche passt. */
import type { Lehrkraft } from '#lib/models/api.gen.ts';

/** „Anna Weber“, leer, solange kein Name eingetragen ist. */
export const lehrkraftName = (l: Pick<Lehrkraft, 'vorname' | 'nachname'>): string => `${l.vorname} ${l.nachname}`.trim();

/** Sucht in Kürzel, Name und Adresse; der Teil nach dem @ ist bei allen derselbe und zählt nicht. */
export function passtZu(l: Lehrkraft, suche: string): boolean {
    const gesucht = suche.trim().toLowerCase();
    return [l.kuerzel, lehrkraftName(l), l.email.split('@')[0]].some((s) => s.toLowerCase().includes(gesucht));
}
