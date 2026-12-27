/**
 * persoenlich.svelte.ts – was nur die angemeldete Person betrifft: die Anträge, zu denen sie als
 * Stelle gefragt ist, und wie weit die Jahresplanung ist. Davon hängen ihre Navigation, das
 * Konto-Menü und der Hinweis auf die Einsatzwünsche ab. Die App-Hülle hält es mit start() aktuell.
 */
import { freigaben } from '#lib/api/freigaben.ts';
import { neuLadenBei } from '#lib/api/live.svelte.ts';
import { planung } from '#lib/api/planung.ts';
import { freigabeLage } from '#lib/components/freigabe/freigabeLage.ts';
import type { Phasenstand } from '#lib/models/api.gen.ts';
import type { AntragFuerBeteiligte, Beteiligung } from '#lib/models/task.ts';

export type Freigabe = AntragFuerBeteiligte & { beteiligung: Beteiligung };

class Persoenlich {
    freigaben = $state.raw<Freigabe[]>([]);
    laedt = $state(true);
    fehler = $state(false);
    phase = $state.raw<Phasenstand | null>(null);
    #anfrage = 0;

    /** Diese Anträge warten auf die eigene Antwort, der nächste Termin zuerst. */
    gefragt = $derived(
        this.freigaben
            .filter((a) => freigabeLage(a.beteiligung, a).art === 'antworten')
            .sort((a, b) => (a.due_date ?? '').localeCompare(b.due_date ?? ''))
    );

    /** Es zählt die Antwort auf die letzte Anfrage. */
    laden = async (): Promise<void> => {
        const diese = ++this.#anfrage;
        try {
            const alle = await freigaben.laden();
            if (diese !== this.#anfrage) return;
            this.freigaben = alle.filter((a): a is Freigabe => !!a.beteiligung);
            this.fehler = false;
        } catch {
            if (diese !== this.#anfrage) return;
            this.fehler = true;
        }
        this.laedt = false;
    };

    start(): () => void {
        this.laedt = true;
        this.freigaben = [];
        this.phase = null;
        void this.laden();
        void this.#phaseLaden();
        const abmelden = [neuLadenBei('antrag_geaendert', this.laden), neuLadenBei('planungsstand', this.#phaseLaden)];
        return () => abmelden.forEach((ab) => ab());
    }

    /** Ohne Antwort fehlt eben der Hinweis auf die Planung. */
    #phaseLaden = async (): Promise<void> => {
        this.phase = await planung.phasenstand().catch(() => this.phase);
    };
}

export const persoenlich = new Persoenlich();
