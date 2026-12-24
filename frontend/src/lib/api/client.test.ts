import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { authState } from '#lib/state/authState.svelte.ts';
import { alsFormular, apiClient } from './client';
import { ApiError } from './errors';

const antwort = (status: number, inhalt: unknown) =>
    new Response(JSON.stringify(inhalt), { status, headers: { 'content-type': 'application/json' } });

describe('apiClient', () => {
    const fetchSpy = vi.fn<typeof fetch>();
    const gesendet = () => {
        const init = fetchSpy.mock.lastCall![1]!;
        return { ...init, headers: init.headers as Headers };
    };

    beforeEach(() => {
        fetchSpy.mockReset().mockImplementation(async () => antwort(200, { ok: true }));
        vi.stubGlobal('fetch', fetchSpy);
        document.cookie = 'csrf_token=geheim';
        authState.isAuthenticated = false;
    });
    afterEach(() => {
        vi.useRealTimers();
        vi.unstubAllGlobals();
    });

    it('schickt JSON mit dem Schlüssel aus dem Cookie und liefert die Antwort', async () => {
        expect(await apiClient.post('/tasks', { title: 'Zoo' })).toEqual({ ok: true });
        expect(fetchSpy.mock.lastCall![0]).toBe('/api/tasks');
        expect(gesendet()).toMatchObject({ method: 'POST', body: '{"title":"Zoo"}', credentials: 'include' });
        expect(gesendet().headers.get('Content-Type')).toBe('application/json');
        expect(gesendet().headers.get('X-CSRF-Token')).toBe('geheim');
    });

    it('überlässt dem Browser den Content-Type einer Datei und gibt ihr mehr Zeit', async () => {
        vi.useFakeTimers();
        fetchSpy.mockImplementation((_, init) => new Promise((_ja, nein) => init!.signal!.addEventListener('abort', () => nein(new Error('aborted')))));
        const hochladen = apiClient.post('/attachments/upload', alsFormular(new File(['x'], 'plan.pdf'))).catch((e) => e);
        expect(gesendet().headers.has('Content-Type')).toBe(false);
        expect((gesendet().body as FormData).get('file')).toMatchObject({ name: 'plan.pdf' });
        vi.advanceTimersByTime(60_000);
        expect(gesendet().signal!.aborted).toBe(false);
        vi.advanceTimersByTime(5 * 60_000);
        expect(await hochladen).toMatchObject({ code: 'TIMEOUT' });
    });

    it('macht aus jeder Ablehnung einen ApiError mit dem Satz des Servers', async () => {
        fetchSpy.mockResolvedValue(antwort(409, { error: 'Über den Antrag ist schon entschieden.' }));
        await expect(apiClient.put('/tasks/1', {})).rejects.toMatchObject({ status: 409, code: 'CONFLICT', message: 'Über den Antrag ist schon entschieden.' });
        fetchSpy.mockRejectedValue(new TypeError('Failed to fetch'));
        await expect(apiClient.get('/tasks')).rejects.toMatchObject({ code: 'NETWORK_ERROR' });
    });

    it('reicht den eigenen Abbruch weiter, statt ihn als Fehler zu melden', async () => {
        const abbruch = new AbortController();
        fetchSpy.mockImplementation((_, init) => new Promise((_ja, nein) => init!.signal!.addEventListener('abort', () => nein(new DOMException('weg', 'AbortError')))));
        const suche = apiClient.get('/tasks', { signal: abbruch.signal }).catch((e: unknown) => e as Error);
        abbruch.abort();
        const e = await suche;
        expect(ApiError.isApiError(e)).toBe(false);
        expect(e).toMatchObject({ name: 'AbortError' });
    });

    it('meldet ab, wenn die Sitzung abgelaufen ist, nicht aber bei einem falschen Passwort', async () => {
        const abmelden = vi.spyOn(authState, 'logout').mockResolvedValue();
        fetchSpy.mockImplementation(async () => antwort(401, { error: 'Bitte prüfen Sie Benutzername und Passwort.' }));
        await expect(apiClient.post('/auth/imap-login', {})).rejects.toMatchObject({ message: 'Bitte prüfen Sie Benutzername und Passwort.' });
        expect(abmelden).not.toHaveBeenCalled();
        authState.isAuthenticated = true;
        await expect(apiClient.get('/tasks')).rejects.toMatchObject({ code: 'AUTHENTICATION_REQUIRED' });
        expect(abmelden).toHaveBeenCalledOnce();
    });
});
