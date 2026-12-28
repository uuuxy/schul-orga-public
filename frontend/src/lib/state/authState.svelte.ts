/**
 * authState.svelte.ts – wer angemeldet ist, wie /auth/check es sagt. Im Browser gespeichert wird
 * davon nichts. Die beiden Anfragen gehen nicht über apiClient: Der meldet hier ab, wenn die Sitzung
 * abgelaufen ist, das wäre ein Import-Zyklus.
 */
import { browser } from '$app/env';
import { applyCsrfHeader } from '#lib/api/csrf.ts';
import { ROLES } from '#lib/constants/roles.ts';
import type { AuthCheckResponse } from '#lib/models/api.gen.ts';

export interface User {
    role: string;
    /** Leitet oder vertritt einen Zweig (Einstellungen → Abteilungen) und sieht „Mein Zweig“. */
    zweigleitung: boolean;
}

const HOECHSTENS_MS = 30_000;

export class AuthState {
    isAuthenticated = $state(false);
    isLoading = $state(true);
    /** Der Server hat auf die Frage, wer angemeldet ist, nicht geantwortet. */
    unerreichbar = $state(false);
    user = $state<User | null>(null);
    email = $state('');
    /** Leer, wer nicht zum Kollegium gehört (Einstellungen → Lehrkräfte), etwa das Sekretariat. */
    kuerzel = $state('');
    /** Was in den Adressen der Schule hinter dem @ steht. Leer, bis der Server geantwortet hat. */
    domain = $state('');

    /** Fragt den Server, ob noch jemand angemeldet ist, und wer. */
    checkAuth = async (): Promise<boolean> => {
        if (!browser) return false;
        this.isLoading = true;
        try {
            const antwort = await this.#anfrage('/api/auth/check');
            if (!antwort.ok) throw new Error(`Status ${antwort.status}`);
            this.#setze(await antwort.json());
            this.unerreichbar = false;
        } catch {
            // Das heißt nicht „abgemeldet“: Statt der Anmeldung zeigt das Root-Layout „Erneut versuchen“.
            this.unerreichbar = true;
            this.isLoading = false;
        }
        return this.isAuthenticated;
    };

    /** Nach einem Abbruch der Live-Verbindung: Meldet ab, wenn der Server die Sitzung nicht mehr kennt. */
    nochAngemeldet = async (): Promise<void> => {
        try {
            const antwort = await this.#anfrage('/api/auth/check');
            const wer: AuthCheckResponse = await antwort.json();
            if (antwort.ok && !wer.authenticated) this.#setze(wer);
        } catch {
            // Keine Verbindung: Dann sagt das die Leiste unten, angemeldet bleibt man.
        }
    };

    logout = async (): Promise<void> => {
        try {
            await this.#anfrage('/api/auth/logout', 'POST');
        } catch (error) {
            console.error('Der Server hat die Abmeldung nicht bestätigt', error);
        }
        if (browser) {
            localStorage.clear();
            sessionStorage.clear();
        }
        this.#setze({ authenticated: false });
    };

    #setze(antwort: AuthCheckResponse): void {
        this.isAuthenticated = antwort.authenticated;
        this.user = antwort.authenticated ? { role: antwort.role ?? ROLES.TEACHER, zweigleitung: antwort.zweigleitung === true } : null;
        this.email = antwort.email ?? '';
        this.kuerzel = antwort.kuerzel ?? '';
        this.domain = antwort.domain ?? this.domain;
        this.isLoading = false;
    }

    #anfrage(pfad: string, method = 'GET'): Promise<Response> {
        const headers = new Headers();
        applyCsrfHeader(headers);
        return fetch(pfad, { method, headers, credentials: 'include', signal: AbortSignal.timeout(HOECHSTENS_MS) });
    }
}

export const authState = new AuthState();
