import { beforeEach, describe, expect, it, vi } from 'vitest';
import { planung } from '#lib/api/planung.ts';
import type { MatrixData, Vorschlag, Wish, Zuteilung } from '#lib/models/api.gen.ts';
import { fach, klasse, lehrkraft, wunsch, zuteilung } from '../../test/planung';
import { eingefuegt } from './eintraege';
import { matrixState } from './matrixState.svelte';
import { uiState } from './uiState.svelte';

const matrix: MatrixData = { classes: [klasse(1, '5g1', 5), klasse(2, '5g2', 5)], subjects: [fach('M')], stunden_je_zelle: { '1-M': 4, '2-M': 5 } };

describe('MatrixState', () => {
    let wuensche: Wish[];
    let zuteilungen: Zuteilung[];

    beforeEach(() => {
        vi.restoreAllMocks();
        wuensche = [wunsch('WEB', 1), wunsch('MUE', 2, 2)];
        zuteilungen = [zuteilung('WEB')];
        vi.spyOn(planung, 'matrix').mockResolvedValue(matrix);
        vi.spyOn(planung, 'wuensche').mockImplementation(async () => wuensche);
        vi.spyOn(planung, 'meineFaecher').mockResolvedValue([fach('M')]);
        vi.spyOn(planung, 'lehrkraefte').mockResolvedValue([{ ...lehrkraft('WEB'), soll: 25 }, { ...lehrkraft('MUE'), soll: null }]);
        vi.spyOn(planung, 'zuteilungen').mockImplementation(async () => zuteilungen);
    });

    const verteilt = () => Object.fromEntries(matrixState.lehrkraefte.map((l) => [l.kuerzel, l.zugeteilt]));

    it('lädt im Assistenten nur, was eine Lehrkraft sehen darf', async () => {
        await matrixState.laden('eigene');
        expect(matrixState.wuensche).toHaveLength(2);
        expect(matrixState.meineFaecher.map((f) => f.id)).toEqual(['M']);
        expect(matrixState.lehrkraefte).toEqual([]);
        expect(planung.lehrkraefte).not.toHaveBeenCalled();
        expect(planung.zuteilungen).not.toHaveBeenCalled();
    });

    it('zählt im Cockpit die zugeteilten Stunden, auch gleich nach dem Verschieben', async () => {
        await matrixState.laden('cockpit');
        expect(verteilt()).toEqual({ WEB: 4, MUE: 0 });
        const neu = zuteilung('WEB', 2);
        vi.spyOn(planung, 'teileZu').mockResolvedValue(neu);
        vi.spyOn(planung, 'entferneZuteilung').mockResolvedValue(undefined);
        await matrixState.verschiebeZuteilung(zuteilungen[0].id, 2, 'M');
        expect(planung.entferneZuteilung).toHaveBeenCalledWith(zuteilungen[0].id);
        expect(matrixState.zuteilungenIn(1, 'M')).toEqual([]);
        expect(matrixState.zuteilungenIn(2, 'M')).toEqual([neu]);
        expect(verteilt()).toEqual({ WEB: 5, MUE: 0 });
    });

    it('verliert nichts, was live kommt, während die Matrix noch lädt', async () => {
        const laedt = matrixState.laden('cockpit');
        const neu = wunsch('ADL', 1);
        matrixState.einarbeiten(() => (matrixState.wuensche = eingefuegt(matrixState.wuensche, neu)));
        await laedt;
        expect(matrixState.wuensche).toEqual([...wuensche, neu]);
    });

    // Sonst stand eine gerade entfernte Zuteilung wieder da, bis jemand neu lud.
    it('behält, was jemand ändert, während die Matrix noch lädt', async () => {
        await matrixState.laden('cockpit');
        const [alt, neu] = [zuteilungen[0], zuteilung('MUE', 2)];
        vi.spyOn(planung, 'entferneZuteilung').mockResolvedValue(undefined);
        vi.spyOn(planung, 'teileZu').mockResolvedValue(neu);
        const laedt = matrixState.laden(); // der Server hat schon geantwortet, noch mit dem alten Stand
        await Promise.all([matrixState.entferneZuteilung(alt.id), matrixState.teileZu(2, 'M', 'MUE')]);
        expect(matrixState.zuteilungen).toEqual([neu]);
        await laedt;
        expect(matrixState.zuteilungen).toEqual([neu]);
    });

    it('zeigt bei mehreren Ladevorgängen den neuesten Stand, egal welcher zuerst fertig ist', async () => {
        const antworten: ((z: Zuteilung[]) => void)[] = [];
        vi.spyOn(planung, 'zuteilungen').mockImplementation(() => new Promise((fertig) => antworten.push(fertig)));
        const [erstes, zweites] = [matrixState.laden('cockpit'), matrixState.laden('cockpit')];
        antworten[0](zuteilungen);
        await new Promise((r) => setTimeout(r));
        expect(matrixState.loading).toBe(true); // das erste zählt nicht mehr, das zweite fehlt noch
        antworten[1]([]);
        await Promise.all([erstes, zweites]);
        expect(matrixState.loading).toBe(false);
        expect(matrixState.zuteilungen).toEqual([]);
    });

    it('lässt eine Zuteilung stehen, wenn sie sich nicht verschieben lässt', async () => {
        await matrixState.laden('cockpit');
        vi.spyOn(planung, 'teileZu').mockRejectedValue(new Error('Netz'));
        const entfernen = vi.spyOn(planung, 'entferneZuteilung');
        await matrixState.verschiebeZuteilung(zuteilungen[0].id, 2, 'M');
        expect(entfernen).not.toHaveBeenCalled();
        expect(matrixState.zuteilungen).toEqual(zuteilungen);
    });

    it('zeigt den Vorschlag so, wie es nach dem Übernehmen aussähe, ohne etwas zu speichern', async () => {
        zuteilungen = [zuteilung('WEB'), zuteilung('WEB', 2, 'M', 'vorschlag')];
        await matrixState.laden('cockpit');
        const neu = { ...zuteilung('MUE', 2, 'M', 'vorschlag'), id: 0 };
        const konflikt = { class_id: 1, subject_id: 'M', kuerzel: ['MUE', 'WEB'] };
        vi.spyOn(planung, 'vorschlag').mockResolvedValue({ zuteilungen: [neu], konflikte: [konflikt], voll: [], luecken: [] });
        expect(matrixState.konfliktImVorschlag(1, 'M')).toBeUndefined();
        await matrixState.zeigeVorschlag();
        expect(matrixState.zuteilungenIn(2, 'M')).toEqual([neu]);
        expect([1, 2].map((klasse) => matrixState.konfliktImVorschlag(klasse, 'M'))).toEqual([true, false]);
        expect(verteilt()).toEqual({ WEB: 4, MUE: 5 });
        matrixState.beendeVorschlag();
        expect(matrixState.zuteilungen).toEqual(zuteilungen);
        expect(verteilt()).toEqual({ WEB: 9, MUE: 0 });
    });

    // Jede Änderung rechnet die Vorschau neu. Kam die Antwort erst nach „Übernehmen“, stand die Leiste wieder da.
    it('lässt einen beendeten Vorschlag beendet, auch wenn noch eine Vorschau unterwegs ist', async () => {
        const vorschlag = (kuerzel: string) => ({ zuteilungen: [zuteilung(kuerzel, 2, 'M', 'vorschlag')], konflikte: [], voll: [], luecken: [] });
        const antworten: ((v: Vorschlag) => void)[] = [];
        vi.spyOn(planung, 'vorschlag').mockImplementation(() => new Promise((fertig) => antworten.push(fertig)));
        const [erste, zweite] = [matrixState.zeigeVorschlag(), matrixState.zeigeVorschlag()];
        antworten[1](vorschlag('MUE'));
        antworten[0](vorschlag('WEB')); // die ältere Anfrage, spät beantwortet
        await Promise.all([erste, zweite]);
        expect(matrixState.vorschlag?.zuteilungen[0].user_kuerzel).toBe('MUE');
        const dritte = matrixState.zeigeVorschlag();
        matrixState.beendeVorschlag();
        antworten[2](vorschlag('WEB'));
        await dritte;
        expect(matrixState.vorschlag).toBeNull();
    });

    it('zeigt nach einem schnellen Wechsel nur das zuletzt gewählte Schuljahr', async () => {
        let erste!: (m: MatrixData) => void;
        vi.spyOn(planung, 'matrix')
            .mockImplementationOnce(() => new Promise((fertig) => (erste = fertig)))
            .mockResolvedValue(matrix);
        uiState.schoolYear = '25/26';
        const alt = matrixState.laden('cockpit');
        uiState.schoolYear = '26/27';
        await matrixState.laden('cockpit');
        erste({ ...matrix, classes: [klasse(9, 'alt', 5)] });
        await alt;
        expect(matrixState.classes.map((k) => k.name)).toEqual(['5g1', '5g2']);
    });
});
