/**
 * antragAbgleich.ts – zwei ändern denselben Antrag, der andere hat zuerst gespeichert. Statt seine
 * Fassung zu überschreiben, kommt sie in das offene Formular; was hier selbst geändert ist, bleibt.
 */
import type { AntragFormular } from '#lib/models/task.ts';
import { angabenAus, type Angabe } from '#lib/utils/angaben.ts';
import { formularart } from './formulararten';

type Felder = Record<string, unknown>;

/** Die Zeit bleibt ganz oder gar nicht: Halb und halb hätte sie niemand so eingetragen. */
const ZEIT = ['is_single_hour', 'single_hour', 'start_hour', 'end_hour', 'school_hours', 'start_time', 'end_time', 'time_start', 'time_end'];

const istObjekt = (x: unknown): x is Felder => !!x && typeof x === 'object';

/** Feld für Feld: Was in eigen noch so dasteht wie in alt, kommt aus neu. */
export function abgleichen(alt: Felder, eigen: Felder, neu: Felder): Felder {
    const geaendert = (feld: string) => JSON.stringify(alt[feld]) !== JSON.stringify(eigen[feld]);
    const eigeneZeit = ZEIT.some(geaendert);
    const ergebnis = { ...eigen };
    for (const [feld, wert] of Object.entries(neu)) {
        const [a, e] = [alt[feld], eigen[feld]];
        if (istObjekt(a) && istObjekt(e) && istObjekt(wert)) ergebnis[feld] = abgleichen(a, e, wert);
        else if (!geaendert(feld) && !(eigeneZeit && ZEIT.includes(feld))) ergebnis[feld] = wert;
    }
    return ergebnis;
}

const alles = (a: AntragFormular): Angabe[] => [
    // Wo der Titel aus den Angaben folgt, fragt das Formular ihn nicht ab.
    ...(formularart(a.category)?.titel ? [] : [{ label: 'Titel', wert: a.title }]),
    { label: 'Termin', wert: a.due_date ?? '' },
    { label: 'Klasse', wert: a.class },
    ...angabenAus(a),
    { label: 'Anhänge', wert: a.attachments.map(({ id }) => id).join() },
];

/** Was sich zwischen zwei Fassungen geändert hat, mit den Namen aus dem Formular: „Termin“, „Ort“. */
export function unterschiede(alt: AntragFormular, neu: AntragFormular): string[] {
    const [vorher, nachher] = [alt, neu].map((a) => new Map(alles(a).map(({ label, wert }) => [label, wert])));
    return [...new Set([...nachher.keys(), ...vorher.keys()])].filter((label) => vorher.get(label) !== nachher.get(label));
}
