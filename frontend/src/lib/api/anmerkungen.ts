/**
 * anmerkungen.ts – Was zu einem Antrag geschrieben wird: Kommentare stehen im Verlauf, alle
 * Beteiligten lesen und schreiben sie; interne Notizen bleiben bei der Schulleitung.
 */
import { apiClient } from './client'

export const anmerkungen = {
    /** Ein Kommentar für alle Beteiligten, er steht danach im Verlauf. */
    kommentieren: async (taskId: number, text: string): Promise<void> => {
        await apiClient.post(`/tasks/${taskId}/kommentare`, { text })
    },

    /** Die internen Notizen, nur für die Schulleitung. */
    notizenSpeichern: async (taskId: number, notizen: string): Promise<void> => {
        await apiClient.patch(`/tasks/${taskId}/notes`, { notes: notizen })
    },
}
