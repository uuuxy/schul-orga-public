/**
 * einstellungen.ts – was Administratoren unter „Einstellungen“ sehen und ändern: Lehrkräfte, Rollen,
 * Abteilungen und Kategorien.
 */
import type { Category, Department, Kollegiumsimport, Lehrkraft } from '#lib/models/api.gen.ts';
import { alsFormular, apiClient } from './client';

/** Was der Dialog einer Kategorie speichert. */
export type Kategoriewerte = Pick<Category, 'name' | 'color' | 'stellen' | 'schultermin'>;
/** Was der Dialog einer Lehrkraft speichert; ohne `id` kommt eine neue dazu. */
export type Lehrkraftwerte = Omit<Lehrkraft, 'id'> & { id?: number };

export const einstellungenApi = {
    lehrkraefte: () => apiClient.get<Lehrkraft[]>('/admin/teachers'),
    speichereLehrkraft: (l: Lehrkraftwerte) => apiClient.post('/admin/teachers', l),
    entferneLehrkraft: (id: number) => apiClient.delete(`/admin/teachers/${id}`),
    /** Was der Import dieser Datei ändern würde. */
    vergleicheKollegium: (datei: File) => apiClient.post<Kollegiumsimport>('/admin/teachers/import/vorschau', alsFormular(datei)),
    importiereKollegium: (datei: File) => apiClient.post<Kollegiumsimport>('/admin/teachers/import', alsFormular(datei)),

    /** Je Adresse die Rolle. */
    rollen: () => apiClient.get<Record<string, string>>('/admin/roles'),
    setzeRolle: (email: string, role: string) => apiClient.post('/admin/roles', { email, role }),

    abteilungen: () => apiClient.get<Department[]>('/admin/departments'),
    speichereAbteilung: (a: Department) => apiClient.post('/admin/departments', a),
    loescheAbteilung: (id: string) => apiClient.delete(`/admin/departments/${encodeURIComponent(id)}`),

    legeKategorieAn: (k: Kategoriewerte) => apiClient.post('/admin/categories', k),
    aendereKategorie: (id: number, k: Kategoriewerte) => apiClient.put(`/admin/categories/${id}`, k),
    loescheKategorie: (id: number) => apiClient.delete(`/admin/categories/${id}`),
};
