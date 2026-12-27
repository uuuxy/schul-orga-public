import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { authState } from '#lib/state/authState.svelte.ts';
import { live, neuLadenBei } from './live.svelte';

const { neuesProgramm } = vi.hoisted(() => ({ neuesProgramm: vi.fn() }));
vi.mock('$app/state', () => ({ updated: { check: neuesProgramm } }));

/** Eine Attrappe, die der Test zum Server macht. */
class Quelle {
    static alle: Quelle[] = [];
    static get letzte(): Quelle {
        return Quelle.alle[Quelle.alle.length - 1];
    }
    onerror: (() => void) | null = null;
    offen = true;
    #hoerer = new Map<string, (e: { data: string }) => void>();
    constructor(readonly url: string) {
        Quelle.alle.push(this);
    }
    addEventListener(art: string, hoerer: (e: { data: string }) => void) {
        this.#hoerer.set(art, hoerer);
    }
    schickt(art: string, inhalt: unknown = null) {
        this.#hoerer.get(art)?.({ data: JSON.stringify(inhalt) });
    }
    reisstAb() {
        this.onerror?.();
    }
    close() {
        this.offen = false;
    }
}

let sichtbar: DocumentVisibilityState = 'visible';
const abmeldungen: (() => void)[] = [];
const zuhoeren = (hoerer: Parameters<typeof live.hoeren>[0]) => {
    const ab = live.hoeren(hoerer);
    abmeldungen.push(ab);
    return ab;
};

beforeEach(() => {
    vi.useFakeTimers();
    vi.stubGlobal('EventSource', Quelle);
    vi.spyOn(authState, 'nochAngemeldet').mockResolvedValue();
    neuesProgramm.mockClear();
    vi.spyOn(document, 'visibilityState', 'get').mockImplementation(() => sichtbar);
    Quelle.alle = [];
    sichtbar = 'visible';
});

afterEach(() => {
    abmeldungen.splice(0).forEach((ab) => ab());
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
});

describe('Live-Verbindung', () => {
    it('teilt eine Verbindung unter allen, die zuhören, und schließt sie mit dem letzten', () => {
        const a = vi.fn();
        const b = vi.fn();
        const abA = zuhoeren(a);
        const abB = zuhoeren(b);
        expect(Quelle.alle).toHaveLength(1);
        expect(Quelle.letzte.url).toBe('/api/events');

        Quelle.letzte.schickt('zuteilung', { id: 5 });
        expect(a).toHaveBeenCalledWith('zuteilung', { id: 5 });
        expect(b).toHaveBeenCalledWith('zuteilung', { id: 5 });

        abA();
        expect(Quelle.letzte.offen).toBe(true);
        abB();
        expect(Quelle.letzte.offen).toBe(false);
    });

    it('verbindet sich nach einem Abbruch neu und meldet „wieder_da“, beim ersten Mal nicht', () => {
        const hoerer = vi.fn();
        zuhoeren(hoerer);
        Quelle.letzte.schickt('verbunden');
        expect(hoerer).not.toHaveBeenCalled();

        Quelle.letzte.reisstAb();
        vi.advanceTimersByTime(1000);
        expect(Quelle.alle).toHaveLength(2);
        Quelle.letzte.schickt('verbunden');
        expect(hoerer).toHaveBeenCalledExactlyOnceWith('wieder_da', null);
    });

    it('gibt nie auf und wartet höchstens 30 Sekunden', () => {
        zuhoeren(vi.fn());
        for (let i = 0; i < 12; i++) {
            Quelle.letzte.reisstAb();
            vi.advanceTimersByTime(30_000);
        }
        expect(Quelle.alle).toHaveLength(13);
    });

    it('wartet im Hintergrund und verbindet sich, sobald das Fenster vorn ist', () => {
        zuhoeren(vi.fn());
        sichtbar = 'hidden';
        Quelle.letzte.reisstAb();
        vi.advanceTimersByTime(60_000);
        expect(Quelle.alle).toHaveLength(1);
        sichtbar = 'visible';
        document.dispatchEvent(new Event('visibilitychange'));
        expect(Quelle.alle).toHaveLength(2);
    });

    it('fragt nach einem Abbruch, ob die Sitzung noch gilt, und danach, ob der Server erneuert wurde', () => {
        zuhoeren(vi.fn());
        Quelle.letzte.schickt('verbunden');
        expect(authState.nochAngemeldet).not.toHaveBeenCalled();
        expect(neuesProgramm).not.toHaveBeenCalled();

        Quelle.letzte.reisstAb();
        expect(authState.nochAngemeldet).toHaveBeenCalledOnce();
        vi.advanceTimersByTime(1000);
        Quelle.letzte.schickt('verbunden');
        expect(neuesProgramm).toHaveBeenCalledOnce();
    });

    it('sagt erst nach einer Weile, dass sie unterbrochen ist', () => {
        zuhoeren(vi.fn());
        Quelle.letzte.schickt('verbunden');
        Quelle.letzte.reisstAb();
        vi.advanceTimersByTime(5000);
        expect(live.unterbrochen).toBe(false);
        Quelle.letzte.reisstAb();
        vi.advanceTimersByTime(5000);
        expect(live.unterbrochen).toBe(true);
        Quelle.letzte.schickt('verbunden');
        expect(live.unterbrochen).toBe(false);
    });
});

describe('neuLadenBei', () => {
    it('lädt bei seinen Ereignissen einmal, auch wenn mehrere kommen, und nach einer Unterbrechung', async () => {
        const laden = vi.fn();
        abmeldungen.push(neuLadenBei('antraege', laden));
        Quelle.letzte.schickt('verbunden');
        Quelle.letzte.schickt('wunsch', { id: 1 });
        await vi.advanceTimersByTimeAsync(1000);
        expect(laden).not.toHaveBeenCalled();

        Quelle.letzte.schickt('antraege');
        Quelle.letzte.schickt('antraege');
        await vi.advanceTimersByTimeAsync(1000);
        expect(laden).toHaveBeenCalledTimes(1);

        Quelle.letzte.reisstAb();
        await vi.advanceTimersByTimeAsync(1000);
        Quelle.letzte.schickt('verbunden');
        await vi.advanceTimersByTimeAsync(1000);
        expect(laden).toHaveBeenCalledTimes(2);
    });

    // Vorher schob jedes Ereignis das Laden weiter hinaus: Im Ansturm stand der Eingang still.
    it('lädt auch, wenn die Ereignisse gar nicht aufhören', async () => {
        const laden = vi.fn();
        abmeldungen.push(neuLadenBei('antraege', laden));
        for (let i = 0; i < 100; i++) {
            Quelle.letzte.schickt('antraege');
            await vi.advanceTimersByTimeAsync(100);
        }
        expect(laden.mock.calls.length).toBeGreaterThanOrEqual(4);
        expect(laden.mock.calls.length).toBeLessThanOrEqual(6);
    });

    it('lädt eins nach dem anderen und danach noch einmal, was inzwischen kam', async () => {
        const fertig: (() => void)[] = [];
        const laden = vi.fn(() => new Promise<void>((ok) => fertig.push(ok)));
        const abmelden = neuLadenBei('antraege', laden);
        Quelle.letzte.schickt('antraege');
        await vi.advanceTimersByTimeAsync(5000);
        Quelle.letzte.schickt('antraege');
        await vi.advanceTimersByTimeAsync(5000);
        expect(laden).toHaveBeenCalledTimes(1);

        fertig[0]();
        await vi.advanceTimersByTimeAsync(5000);
        expect(laden).toHaveBeenCalledTimes(2);

        Quelle.letzte.schickt('antraege');
        abmelden();
        fertig[1]();
        await vi.advanceTimersByTimeAsync(5000);
        expect(laden).toHaveBeenCalledTimes(2);
    });
});
