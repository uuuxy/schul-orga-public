import { describe, expect, it, vi } from 'vitest';
import { wunschmenue, zuteilungsmenue } from './zellenmenue';
import type { ZellenEintrag } from './zellenEintraege';

const eintrag = (kuerzel: string, prio: number | null, zugeteilt = false) => ({ kuerzel, prio, wunsch: null, zuteilung: zugeteilt ? { id: 1 } : null }) as unknown as ZellenEintrag;

describe('zuteilungsmenue', () => {
    it('bietet erst an, wer sich die Zelle wünscht, dann alle anderen, das Entfernen und die Dossiers', () => {
        const tun = { zuteilen: vi.fn(), andere: vi.fn(), entfernen: vi.fn(), dossier: vi.fn() };
        const menue = zuteilungsmenue([eintrag('KLE', null, true), eintrag('MUE', 1), eintrag('WEB', 3)], tun);
        expect(menue.map((m) => [m.label, !!m.trenner])).toEqual([
            ['MUE zuteilen (Sehr gern)', false], ['WEB zuteilen (Wenn nötig)', false],
            ['Andere Lehrkraft zuteilen …', true], ['Zuteilung von KLE entfernen', true],
            ['Dossier von KLE', true], ['Dossier von MUE', false], ['Dossier von WEB', false],
        ]);
        menue[1].aktion?.();
        expect(tun.zuteilen).toHaveBeenCalledWith('WEB');
        // Was der Vorschlag nur zeigt, ist noch nicht gespeichert: Es lässt sich festlegen, nicht entfernen.
        const vorgeschlagen = { ...eintrag('ADL', 2), zuteilung: { id: 0 } } as unknown as ZellenEintrag;
        expect(zuteilungsmenue([vorgeschlagen], tun).map((m) => m.label)).toEqual(['ADL zuteilen (Gern)', 'Andere Lehrkraft zuteilen …', 'Dossier von ADL']);
        expect(zuteilungsmenue([], tun).map((m) => [m.label, !!m.trenner])).toEqual([['Andere Lehrkraft zuteilen …', false]]);
    });
});

describe('wunschmenue', () => {
    it('zeigt die Stufen als Wahl und löscht nur, was es gibt', () => {
        const tun = { waehlen: vi.fn(), loeschen: vi.fn() };
        expect(wunschmenue(null, tun).map((m) => [m.label, m.gewaehlt])).toEqual([['Sehr gern', false], ['Gern', false], ['Wenn nötig', false]]);
        const mitWunsch = wunschmenue(2, tun);
        expect(mitWunsch.map((m) => m.gewaehlt)).toEqual([false, true, false, undefined]);
        mitWunsch[0].aktion?.();
        mitWunsch[3].aktion?.();
        expect(tun.waehlen).toHaveBeenCalledWith(1);
        expect(tun.loeschen).toHaveBeenCalledOnce();
    });
});
