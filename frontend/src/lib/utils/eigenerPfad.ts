/**
 * eigenerPfad.ts – ein Ziel aus der Adresse (?redirect= nach der Anmeldung, ?zurueck= nach dem
 * Bearbeiten). Es gilt nur im eigenen Programm, sonst führte ein präparierter Link auf eine fremde
 * Seite.
 */
export function eigenerPfad(ziel: string | null, sonst: string): string {
    if (!ziel) return sonst;
    try {
        const { origin, pathname, search, hash } = new URL(ziel, location.origin);
        return origin === location.origin ? pathname + search + hash : sonst;
    } catch {
        return sonst;
    }
}
