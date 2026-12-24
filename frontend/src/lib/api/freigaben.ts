/**
 * freigaben.ts – „Meine Freigaben“: die Anträge, an denen die angemeldete Person als Stelle
 * beteiligt ist, und ihre Antwort darauf, ohne Link aus der Mail (Schritt 8).
 */
import { apiClient } from './client'
import type { AntragFuerBeteiligte } from '../models/task'

export const freigaben = {
    laden: (): Promise<AntragFuerBeteiligte[]> => apiClient.get<AntragFuerBeteiligte[]>('/freigaben'),

    /** Zustimmen (Kommentar freiwillig) oder Einwand (mit Begründung), bis zur Entscheidung. */
    antworten: async (antragId: number, zustimmung: boolean, text: string): Promise<void> => {
        await apiClient.post(`/tasks/${antragId}/antwort`, { zustimmung, text })
    },
}
