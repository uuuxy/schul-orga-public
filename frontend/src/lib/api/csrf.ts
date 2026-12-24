/**
 * csrf.ts – Abhängigkeitsfreie Cookie-/CSRF-Helfer.
 *
 * Bewusst ohne Imports gehalten: Diese Logik wird sowohl vom zentralen
 * API-Client (client.ts) als auch vom Auth-State (authState.svelte.ts)
 * benötigt. authState darf client.ts nicht importieren, da client.ts
 * seinerseits authState für das 401-Handling importiert – das wäre ein
 * Import-Zyklus. Die gemeinsame Logik lebt deshalb hier.
 */

/**
 * Liest ein Cookie anhand seines Namens.
 */
export function getCookie(name: string): string | null {
    if (typeof document === 'undefined') return null;
    const value = `; ${document.cookie}`;
    const parts = value.split(`; ${name}=`);
    if (parts.length === 2) return parts.pop()?.split(';').shift() || null;
    return null;
}

/**
 * Setzt den X-CSRF-Token-Header aus dem csrf_token-Cookie, sofern vorhanden
 * und nicht bereits explizit vom Aufrufer gesetzt.
 */
export function applyCsrfHeader(headers: Headers): void {
    const csrfToken = getCookie('csrf_token');
    if (csrfToken && !headers.has('X-CSRF-Token')) {
        headers.set('X-CSRF-Token', csrfToken);
    }
}
