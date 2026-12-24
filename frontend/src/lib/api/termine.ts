/**
 * termine.ts – die Termine der Anträge: genehmigte, auch aus dem Archiv, und noch nicht entschiedene.
 * Im Kalender der Schulleitung alle; nach Zweig nur die Schultermine, für die Zweigleitung und ihre
 * Vertretung die der eigenen Zweige („Mein Zweig“). Wer keinen Zweig leitet, bekommt leere Listen.
 */
import { apiClient } from './client'
import type { Termin, Zweigtermine } from '../models/api.gen'

export type { Termin, Zweigtermine }

const zeitraum = (von: string, bis: string) => new URLSearchParams({ von, bis })

/** von und bis wie „2026-12-31“; ohne bis gibt es kein Ende. */
export const zweigtermineLaden = (von: string, bis: string): Promise<Zweigtermine> =>
    apiClient.get<Zweigtermine>(`/zweigtermine?${zeitraum(von, bis)}`)

export const termineLaden = (von: string, bis: string, signal?: AbortSignal): Promise<Termin[]> =>
    apiClient.get<Termin[]>(`/termine?${zeitraum(von, bis)}`, { signal })
