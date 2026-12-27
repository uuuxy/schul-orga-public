/**
 * notizen.svelte.ts – die internen Notizen zu einem Antrag. Sie speichern sich selbst: kurz nach dem
 * letzten Anschlag, beim Verlassen des Feldes und beim Wechsel zu einem anderen Antrag. Schreiben
 * zwei zugleich, stehen danach beide Texte da.
 */
import { anmerkungen } from '#lib/api/anmerkungen.ts';
import { ApiError } from '#lib/api/errors.ts';
import { taskService } from '#lib/api/taskService.ts';

const PAUSE_MS = 1000;

const zeilen = (text: string): string[] => (text ? text.split('\n') : []);

/** Der neue Text und darunter, was hier anders ist als vorher: Dort steht auch der Cursor, wer gerade
 *  schreibt, schreibt also in der eigenen Zeile weiter. */
export function zusammen(vorher: string, eigener: string, neuer: string): string {
    if (neuer === vorher || neuer === eigener) return eigener;
    const [v, e] = [zeilen(vorher), zeilen(eigener)];
    const kurz = Math.min(v.length, e.length);
    let oben = 0;
    while (oben < kurz && v[oben] === e[oben]) oben++;
    let unten = 0;
    while (unten < kurz - oben && v.at(-1 - unten) === e.at(-1 - unten)) unten++;
    const ersetzt = v.slice(oben, v.length - unten);
    return [...zeilen(neuer).filter((zeile) => !ersetzt.includes(zeile)), ...e.slice(oben, e.length - unten)].join('\n');
}

export class Notizen {
    text = $state('');
    fehler = $state(false);
    /** Erst nach dem ersten eigenen Speichern sagt das Feld „Gespeichert“. */
    gesichert = $state(false);
    #gespeichert = $state('');
    #uhr: ReturnType<typeof setTimeout> | undefined;
    #zuletzt = Promise.resolve();

    constructor(
        private id: number,
        notizen: string,
    ) {
        this.text = this.#gespeichert = notizen;
    }

    /** Hier steht etwas, das noch nicht gespeichert ist. */
    get offen(): boolean {
        return this.text !== this.#gespeichert;
    }

    /** Jemand anderes hat etwas notiert. Wer gerade selbst schreibt, bekommt es beim Speichern dazu. */
    zeigen(notizen: string): void {
        if (!this.offen) this.text = this.#gespeichert = notizen;
    }

    spaeterSpeichern = (): void => {
        clearTimeout(this.#uhr);
        this.#uhr = setTimeout(this.speichern, PAUSE_MS);
    };

    /** Eins nach dem anderen, sonst käme sich das Feld selbst in die Quere. */
    speichern = (): void => {
        clearTimeout(this.#uhr);
        this.#zuletzt = this.#zuletzt.then(this.#senden);
    };

    #senden = async (): Promise<void> => {
        const stand = this.text;
        if (stand === this.#gespeichert) return;
        try {
            await anmerkungen.notizenSpeichern(this.id, this.#gespeichert, stand);
            this.#gespeichert = stand;
            this.gesichert = true;
            this.fehler = false;
        } catch (e) {
            if (ApiError.isConflict(e) && (await this.#nachgezogen())) return this.#senden();
            this.fehler = true;
        }
    };

    /** Jemand anderes war schneller: Sein Text kommt dazu. */
    async #nachgezogen(): Promise<boolean> {
        const antrag = await taskService.get(this.id).catch(() => null);
        const neu = antrag?.internal_notes ?? '';
        if (!antrag || neu === this.#gespeichert) return false;
        this.text = zusammen(this.#gespeichert, this.text, neu);
        this.#gespeichert = neu;
        return true;
    }
}
