/**
 * client.ts – alle Anfragen an den Server: JSON hin und zurück, der CSRF-Schlüssel aus dem Cookie,
 * eine Zeitgrenze, und jeder Fehler ein ApiError mit einem Satz zum Anzeigen.
 */
import { authState } from '#lib/state/authState.svelte.ts';
import { applyCsrfHeader } from './csrf';
import { ApiError } from './errors';

export const API_BASE = import.meta.env.VITE_API_BASE_URL || '/api';

const HOECHSTENS_MS = 30_000;
/** Ein Anhang von 10 MB braucht über das Handynetz länger; der Server wartet genauso lange. */
const DATEI_HOECHSTENS_MS = 5 * 60_000;

/** Zum Abbrechen, etwa wenn sich die Suche schon wieder geändert hat. */
interface Abbrechbar {
    signal?: AbortSignal;
}

async function anfrage<T>(method: string, pfad: string, daten?: unknown, { signal }: Abbrechbar = {}): Promise<T> {
    const datei = daten instanceof FormData;
    const headers = new Headers();
    if (daten !== undefined && !datei) headers.set('Content-Type', 'application/json');
    applyCsrfHeader(headers);
    const body = daten === undefined || datei ? daten : JSON.stringify(daten);

    const abbruch = new AbortController();
    const uhr = setTimeout(() => abbruch.abort(), datei ? DATEI_HOECHSTENS_MS : HOECHSTENS_MS);
    signal?.addEventListener('abort', () => abbruch.abort());
    try {
        const antwort = await fetch(API_BASE + pfad, { method, headers, body, credentials: 'include', signal: abbruch.signal });
        if (!antwort.ok) throw await abgelehnt(antwort);
        return (await inhalt(antwort)) as T;
    } catch (e) {
        // Wer selbst abbricht, bekommt seinen AbortError zurück; sonst war es die Zeitgrenze.
        if (signal?.aborted || ApiError.isApiError(e)) throw e;
        throw abbruch.signal.aborted ? ApiError.timeout() : ApiError.networkError(e);
    } finally {
        clearTimeout(uhr);
    }
}

const inhalt = (antwort: Response): Promise<unknown> =>
    antwort.headers.get('content-type')?.includes('application/json') ? antwort.json() : antwort.text();

async function abgelehnt(antwort: Response): Promise<ApiError> {
    // Die Sitzung ist abgelaufen: Das Root-Layout führt zur Anmeldung und danach hierher zurück.
    if (antwort.status === 401 && authState.isAuthenticated) {
        void authState.logout();
        return new ApiError(401, 'AUTHENTICATION_REQUIRED', 'Ihre Anmeldung ist abgelaufen. Bitte melden Sie sich wieder an.');
    }
    return ApiError.fromResponse(antwort, await inhalt(antwort).catch(() => null));
}

export const apiClient = {
    get: <T = unknown>(pfad: string, init?: Abbrechbar) => anfrage<T>('GET', pfad, undefined, init),
    post: <T = unknown>(pfad: string, daten: unknown = {}) => anfrage<T>('POST', pfad, daten),
    put: <T = unknown>(pfad: string, daten: unknown) => anfrage<T>('PUT', pfad, daten),
    patch: <T = unknown>(pfad: string, daten: unknown) => anfrage<T>('PATCH', pfad, daten),
    delete: <T = unknown>(pfad: string) => anfrage<T>('DELETE', pfad),
};

/** Eine Datei zum Hochladen; der Server erwartet sie im Feld „file“. */
export function alsFormular(datei: Blob, name = (datei as File).name): FormData {
    const daten = new FormData();
    daten.append('file', datei, name);
    return daten;
}
