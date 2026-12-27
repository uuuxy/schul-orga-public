/**
 * live.svelte.ts – die eine Live-Verbindung zum Server (Server-Sent Events, GET /api/events).
 *
 * Ändert sich etwas, schickt der Server ein Ereignis, und offene Seiten zeigen sofort den neuen
 * Stand (backend/internal/api/live). Die Verbindung steht, solange jemand zuhört, und gibt nie
 * auf: Reißt sie ab, kommt sie mit wachsendem Abstand wieder, sofort, sobald das Netz zurück ist
 * oder jemand das Fenster nach vorn holt. Was dazwischen passiert ist, weiß niemand; darum folgt
 * auf jede neue Verbindung „wieder_da“, und die Seiten laden nach.
 */
import { browser } from '$app/env';
import { updated } from '$app/state';
import { authState } from '#lib/state/authState.svelte.ts';
import { API_BASE } from './client';

/** Die Ereignisse, wie der Server sie nennt (live/hub.go). */
const ARTEN = [
    'antraege',
    'antrag_geaendert',
    'planungsstand',
    'klassen',
    'zuteilungen',
    'wunsch',
    'wunsch_geloescht',
    'zuteilung',
    'zuteilung_geloescht',
] as const;

export type LiveArt = (typeof ARTEN)[number];
type Hoerer = (art: LiveArt | 'wieder_da', inhalt: unknown) => void;

const ERSTER_ABSTAND_MS = 1000;
const LAENGSTER_ABSTAND_MS = 30_000;
/** So lange darf sie weg sein, bevor ein Hinweis erscheint; meist ist sie vorher wieder da. */
const HINWEIS_NACH_MS = 8000;
const SAMMELN_MS = 300;
const SPAETESTENS_MS = 2000;

class LiveVerbindung {
    /** Steht die Verbindung länger nicht, sagt es die Leiste unten (Verbindungsleiste). */
    unterbrochen = $state(false);

    #hoerer = new Set<Hoerer>();
    #quelle: EventSource | null = null;
    #warDa = false;
    #versuche = 0;
    #naechster: ReturnType<typeof setTimeout> | undefined;
    #hinweis: ReturnType<typeof setTimeout> | undefined;

    /** Meldet einen Zuhörer an; die Rückgabe meldet ihn ab, passend für onMount und $effect. */
    hoeren(hoerer: Hoerer): () => void {
        this.#hoerer.add(hoerer);
        if (browser && this.#hoerer.size === 1) {
            document.addEventListener('visibilitychange', this.#sofort);
            window.addEventListener('online', this.#sofort);
            this.#verbinden();
        }
        return () => {
            this.#hoerer.delete(hoerer);
            if (browser && this.#hoerer.size === 0) this.#beenden();
        };
    }

    #verbinden(): void {
        const quelle = new EventSource(`${API_BASE}/events`, { withCredentials: true });
        this.#quelle = quelle;
        this.#hinweis ??= setTimeout(() => (this.unterbrochen = true), HINWEIS_NACH_MS);
        quelle.addEventListener('verbunden', () => {
            clearTimeout(this.#hinweis);
            this.#hinweis = undefined;
            this.unterbrochen = false;
            this.#versuche = 0;
            if (this.#warDa) {
                this.#melden('wieder_da', null);
                void updated.check(); // Nach einem Update liefert der Server ein neues Programm (Verbindungsleiste).
            }
            this.#warDa = true;
        });
        for (const art of ARTEN) {
            quelle.addEventListener(art, (e: MessageEvent<string>) => this.#melden(art, JSON.parse(e.data)));
        }
        quelle.onerror = () => {
            quelle.close();
            if (this.#quelle !== quelle) return;
            this.#quelle = null;
            void authState.nochAngemeldet(); // Vielleicht ist nur die Sitzung abgelaufen.
            const abstand = Math.min(ERSTER_ABSTAND_MS * 2 ** this.#versuche++, LAENGSTER_ABSTAND_MS);
            this.#naechster = setTimeout(this.#sofort, abstand);
            this.#hinweis ??= setTimeout(() => (this.unterbrochen = true), HINWEIS_NACH_MS);
        };
    }

    /** Ein Fenster im Hintergrund wartet, bis es wieder vorn ist. */
    readonly #sofort = (): void => {
        if (this.#quelle || document.visibilityState === 'hidden') return;
        clearTimeout(this.#naechster);
        this.#verbinden();
    };

    #beenden(): void {
        document.removeEventListener('visibilitychange', this.#sofort);
        window.removeEventListener('online', this.#sofort);
        clearTimeout(this.#naechster);
        clearTimeout(this.#hinweis);
        this.#hinweis = undefined;
        this.#quelle?.close();
        this.#quelle = null;
        this.#warDa = false;
        this.#versuche = 0;
        this.unterbrochen = false;
    }

    #melden(art: LiveArt | 'wieder_da', inhalt: unknown): void {
        for (const hoerer of this.#hoerer) hoerer(art, inhalt);
    }
}

export const live = new LiveVerbindung();

/**
 * Lädt neu, sobald eines dieser Ereignisse kommt, und nach jeder Unterbrechung. Kommen mehrere
 * kurz hintereinander, etwa nach einer Sammelaktion, lädt es einmal; hört es gar nicht auf, weil
 * gerade viele arbeiten, trotzdem alle paar Sekunden, eins nach dem anderen. Gibt die Abmeldung zurück.
 */
export function neuLadenBei(arten: LiveArt | LiveArt[], laden: () => unknown): () => void {
    const gesucht: string[] = [arten, 'wieder_da'].flat();
    let uhr: ReturnType<typeof setTimeout> | undefined;
    let seit: number | null = null; // das erste Ereignis, das noch nicht geladen ist
    let laedt = false;

    const los = async (): Promise<void> => {
        seit = null;
        laedt = true;
        try {
            await laden();
        } finally {
            laedt = false;
            planen();
        }
    };
    function planen(): void {
        if (laedt || seit === null) return;
        clearTimeout(uhr);
        uhr = setTimeout(los, Math.max(0, Math.min(SAMMELN_MS, seit + SPAETESTENS_MS - Date.now())));
    }
    const abmelden = live.hoeren((art) => {
        if (!gesucht.includes(art)) return;
        seit ??= Date.now();
        planen();
    });
    return () => {
        clearTimeout(uhr);
        seit = null;
        abmelden();
    };
}
