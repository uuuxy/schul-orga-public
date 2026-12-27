/**
 * errors.ts – was schiefging, wenn eine Anfrage an den Server scheitert. Die Meldung ist der Satz,
 * den der Server dazu schickt, sonst ein eigener; beide lassen sich so anzeigen.
 */
export type ApiErrorCode =
    | 'NETWORK_ERROR'
    | 'TIMEOUT'
    | 'VALIDATION_ERROR'
    | 'AUTHENTICATION_REQUIRED'
    | 'FORBIDDEN'
    | 'NOT_FOUND'
    | 'CONFLICT'
    | 'RATE_LIMITED'
    | 'SERVER_ERROR'
    | 'UNKNOWN';

const JE_STATUS: Record<number, ApiErrorCode> = {
    400: 'VALIDATION_ERROR', 401: 'AUTHENTICATION_REQUIRED', 403: 'FORBIDDEN', 404: 'NOT_FOUND', 409: 'CONFLICT',
    429: 'RATE_LIMITED', 500: 'SERVER_ERROR', 502: 'SERVER_ERROR', 503: 'SERVER_ERROR', 504: 'SERVER_ERROR',
};

/** Der Satz des Servers: { error } oder { message }, auch wenn das JSON als Text ankommt. */
function satzDesServers(body: unknown): string {
    let inhalt = body;
    if (typeof body === 'string') {
        try {
            inhalt = JSON.parse(body);
        } catch {
            // Kein JSON: Ein kurzer Text ist die Meldung selbst, eine ganze Seite (Proxy) nicht.
            return body.length < 500 && !body.trimStart().startsWith('<') ? body.trim() : '';
        }
    }
    if (inhalt === null || typeof inhalt !== 'object') return '';
    const { error, message } = inhalt as Record<string, unknown>;
    return [error, message].find((s): s is string => typeof s === 'string') ?? '';
}

export class ApiError extends Error {
    /** HTTP-Status; 0, wenn keine Antwort kam. */
    readonly status: number;
    readonly code: ApiErrorCode;

    constructor(status: number, code: ApiErrorCode, message: string, options?: ErrorOptions) {
        super(message, options);
        this.name = 'ApiError';
        this.status = status;
        this.code = code;
    }

    static fromResponse(res: Response, body: unknown): ApiError {
        const satz = satzDesServers(body) || 'Der Server hat die Anfrage nicht angenommen. Bitte versuchen Sie es noch einmal.';
        return new ApiError(res.status, JE_STATUS[res.status] ?? 'UNKNOWN', satz);
    }

    /** Der Browser nennt den Grund nur auf Englisch („Failed to fetch“), er steht in cause. */
    static networkError(grund?: unknown): ApiError {
        return new ApiError(0, 'NETWORK_ERROR', 'Keine Verbindung zum Server. Bitte prüfen Sie Ihre Internetverbindung.', { cause: grund });
    }

    static timeout(): ApiError {
        return new ApiError(0, 'TIMEOUT', 'Der Server antwortet nicht. Bitte versuchen Sie es noch einmal.');
    }

    static isApiError(error: unknown): error is ApiError {
        return error instanceof ApiError;
    }

    /** Es kam keine Antwort des Programms: kein Netz, Zeit abgelaufen, oder der Server startet gerade neu. */
    static ohneVerbindung(error: unknown): boolean {
        return ApiError.isApiError(error) && [0, 502, 503, 504].includes(error.status);
    }

    /** 409: Es passt nicht mehr zu dem, was gespeichert ist. Jemand anderes war schneller, oder ein
     *  Wert, der eindeutig sein muss (Name, E-Mail-Adresse), ist schon vergeben. */
    static isConflict(error: unknown): boolean {
        return ApiError.isApiError(error) && error.code === 'CONFLICT';
    }
}

/** Was der Server zu einem Fehler sagt; wo er nichts sagt, der eigene Satz. */
export const fehlertext = (e: unknown, sonst: string): string => (ApiError.isApiError(e) && e.message ? e.message : sonst);
