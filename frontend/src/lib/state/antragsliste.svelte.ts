/**
 * antragsliste.svelte.ts – die Liste unter „Anträge → Alle“: Filter, geladene Anträge, Zahlen am
 * Filter und Auswahl. Sie bleibt stehen, wenn man die Seite verlässt und wiederkommt.
 */
import { SvelteSet } from 'svelte/reactivity';
import { taskService } from '#lib/api/taskService.ts';
import { abfrageAus, ARCHIV, OHNE_FILTER, type Antragsfilter } from '#lib/components/antraege/filter.ts';
import type { Task } from '#lib/models/task.ts';

const SEITE = 50;
/** Beim Tippen in der Suche fragt die Liste erst nach dieser Pause, nicht bei jedem Anschlag. */
const PAUSE_MS = 250;

class Antragsliste {
    filter = $state<Antragsfilter>({ ...OHNE_FILTER });
    antraege = $state.raw<Task[]>([]);
    zahlen = $state.raw<Record<string, number>>({});
    /** Wie viele Anträge zum Filter passen; geladen sind höchstens `anzahl`. */
    gesamt = $state(0);
    /** Ob „Weitere anzeigen“ noch etwas bringt: Mehr als 1000 schickt der Server nicht. */
    mehr = $state(false);
    geladen = $state(false);
    laedt = $state(false);
    fehler = $state(false);
    /** Angekreuzte Anträge, für Aktionen mit mehreren auf einmal. */
    auswahl = new SvelteSet<number>();
    #anzahl = $state(SEITE);
    #abbruch: AbortController | null = null;
    #gesucht = '';

    imArchiv = $derived(this.filter.status === ARCHIV);
    ausgewaehlte = $derived(this.antraege.filter((a) => this.auswahl.has(a.id)));

    /** Ändert den Filter und beginnt wieder oben. Das Archiv zeigt zuerst, was zuletzt war. */
    filtern(aenderung: Partial<Antragsfilter>): void {
        const warArchiv = this.imArchiv;
        Object.assign(this.filter, aenderung);
        if (this.imArchiv !== warArchiv) this.filter.sortierung = this.imArchiv ? 'termin_ab' : 'termin';
        this.#anzahl = SEITE;
        this.auswahl.clear();
    }

    weitere(): void {
        this.#anzahl += SEITE;
    }

    /** Lädt, was zum Filter gehört, und merkt sich nur die jüngste Anfrage. In einem $effect
     *  aufgerufen lädt es bei jeder Änderung des Filters neu. */
    async laden(): Promise<void> {
        const abfrage = abfrageAus(this.filter);
        const anzahl = this.#anzahl;
        this.#abbruch?.abort();
        const abbruch = (this.#abbruch = new AbortController());
        this.laedt = true;
        const getippt = this.filter.suche !== this.#gesucht;
        this.#gesucht = this.filter.suche;
        try {
            if (getippt) await new Promise((weiter) => setTimeout(weiter, PAUSE_MS));
            if (abbruch.signal.aborted) return;
            const antwort = await taskService.list(1, anzahl, abfrage, abbruch.signal);
            this.antraege = antwort.data ?? [];
            this.gesamt = antwort.meta.total_items;
            this.mehr = this.gesamt > this.antraege.length && this.antraege.length >= anzahl;
            this.zahlen = antwort.counts ?? this.zahlen;
            this.fehler = false;
            this.geladen = true;
        } catch {
            if (!abbruch.signal.aborted) this.fehler = true;
        } finally {
            if (this.#abbruch === abbruch) this.laedt = false;
        }
    }
}

export const antragsliste = new Antragsliste();
