import { describe, expect, it } from 'vitest';
import { ApiError, fehlertext } from './errors';

const antwort = (status: number, body: unknown) => ApiError.fromResponse(new Response(null, { status, statusText: 'Bad Request' }), body);

describe('ApiError', () => {
    it('kennt die Art je Status', () => {
        const arten = {
            400: 'VALIDATION_ERROR', 401: 'AUTHENTICATION_REQUIRED', 403: 'FORBIDDEN', 404: 'NOT_FOUND', 409: 'CONFLICT',
            418: 'UNKNOWN', 429: 'RATE_LIMITED', 500: 'SERVER_ERROR', 503: 'SERVER_ERROR',
        };
        for (const [status, code] of Object.entries(arten)) expect(antwort(Number(status), null).code).toBe(code);
        expect(ApiError.isConflict(antwort(409, null))).toBe(true);
        expect(ApiError.isConflict(new Error('409'))).toBe(false);
    });

    it('nimmt den Satz des Servers, auch wenn das JSON als Text ankommt', () => {
        expect(antwort(400, { error: 'Das Datum fehlt.' }).message).toBe('Das Datum fehlt.');
        expect(antwort(400, { message: 'Zu spät.' }).message).toBe('Zu spät.');
        expect(antwort(400, '{"error":"Das Datum fehlt."}').message).toBe('Das Datum fehlt.');
        expect(antwort(400, 'Das Datum fehlt.\n').message).toBe('Das Datum fehlt.');
    });

    it('zeigt weder Statustexte auf Englisch noch die Fehlerseite eines Proxys', () => {
        for (const body of [null, '', { sonstiges: 1 }, '{"sonstiges":1}', '<html>502 Bad Gateway</html>', 'x'.repeat(500)]) {
            expect(antwort(502, body).message).toMatch(/^Der Server hat die Anfrage nicht angenommen/);
        }
    });

    it('sagt ohne Verbindung auf Deutsch, was los ist', () => {
        const grund = new TypeError('Failed to fetch');
        const fehler = ApiError.networkError(grund);
        expect([fehler.status, fehler.code, fehler.cause]).toEqual([0, 'NETWORK_ERROR', grund]);
        expect(fehler.message).toMatch(/^Keine Verbindung zum Server/);
        expect(ApiError.timeout().code).toBe('TIMEOUT');
    });

    it('fehlertext: der Satz des Servers, sonst der eigene', () => {
        expect(fehlertext(antwort(403, { error: 'Die Abfrage ist beendet.' }), 'Ging nicht.')).toBe('Die Abfrage ist beendet.');
        expect(fehlertext(new TypeError('x is undefined'), 'Ging nicht.')).toBe('Ging nicht.');
    });
});
