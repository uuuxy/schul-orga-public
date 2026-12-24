/**
 * antragAendern.ts – Einen Antrag ändern, über das Formular, mit dem er gestellt wurde: die
 * Lehrkraft ihren eigenen, die Schulleitung jeden, vor der Entscheidung (Schritt 8).
 */
import { apiClient } from './client'
import type { AntragFormular, CreateTaskPayload } from '../models/task'

export const antragAendern = {
    /** Der Antrag fürs Formular; 409, wenn über ihn schon entschieden ist. */
    laden: (id: number): Promise<AntragFormular> => apiClient.get<AntragFormular>(`/tasks/${id}/formular`),

    /** Speichert alle Angaben; die Anhänge sind danach genau die mitgeschickten. */
    speichern: async (id: number, payload: CreateTaskPayload): Promise<void> => {
        await apiClient.put(`/tasks/${id}`, payload)
    },
}
