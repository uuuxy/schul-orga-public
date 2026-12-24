/**
 * links.ts – die Seiten hinter den Links aus den Mails: der Link einer Stelle und der Status-Link der
 * Lehrkraft. Beide gelten ohne Anmeldung, der Schlüssel steht im Link.
 */
import { error } from '@sveltejs/kit';
import type { AntragFuerBeteiligte, AntragOhneInternes } from '#lib/models/task.ts';
import { apiClient } from './client';
import { ApiError, fehlertext } from './errors';

const antragLaden = <T>(pfad: string, token: string): Promise<T> =>
    apiClient.get<T>(`/tasks/${pfad}/${encodeURIComponent(token)}`).catch((e: unknown) => {
        // Die Fehlerseite zeigt den Satz.
        error(ApiError.isApiError(e) && e.status ? e.status : 503, fehlertext(e, 'Der Antrag konnte nicht geladen werden.'));
    });

export const links = {
    freigabe: (token: string) => antragLaden<AntragFuerBeteiligte>('approve', token),
    status: async (token: string) => (await antragLaden<{ task: AntragOhneInternes }>('track', token)).task,

    /** Die Stelle antwortet: zustimmen (Kommentar freiwillig) oder Einwand (mit Begründung). */
    antworten: async (token: string, zustimmung: boolean, text: string): Promise<void> => {
        await apiClient.post('/tasks/approve', { token, zustimmung, text });
    },

    /** Die Stelle schreibt einen Kommentar, etwa eine Rückfrage. */
    kommentieren: async (token: string, text: string): Promise<void> => {
        await apiClient.post('/tasks/approve/kommentar', { token, text });
    },
};
