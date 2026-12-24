/**
 * angaben.ts – was in einem Antrag steht, zum Lesen: Beschriftung und Wert in der Reihenfolge des
 * Formulars. Detailansicht, Karten, Link-Seiten und Druck zeigen alle dasselbe (task/Angaben.svelte).
 * Termin, Klasse und Lehrkraft fehlen hier, sie stehen im Kopf des Antrags.
 */
import type {
    EventDetails,
    PlanungMitteilungDetails,
    RaumAenderungDetails,
    Task,
    UnterrichtsbesuchDetails,
    UnterrichtsbesuchParticipant,
    WanderzettelDetails,
    WeihnachtsfeierDetails,
} from '#lib/models/task.ts';
import type { MitFormular } from '#lib/logic/formulararten.ts';
import { stundenText, wahlText, zeitText } from './stundenText';

export interface Angabe {
    label: string;
    wert: string;
    /** Freitext: über die ganze Breite, mit seinen Zeilenumbrüchen. */
    lang?: boolean;
}

/** Aus älteren Anträgen kann alles fehlen; was leer ist, fällt am Ende weg. */
type Lesbar<T> = { [K in keyof T]?: T[K] extends object ? Lesbar<T[K]> : T[K] };
type Leser<T> = (a: Lesbar<T>) => { label: string; wert?: string | false; lang?: boolean }[];

/** „R101 (5.–6. Stunde)“ */
const mitStunde = (text?: string, stunde?: string): string =>
    text && stunde ? `${text} (${stundenText(stunde)})` : (text ?? '');
const person = (p?: Lesbar<UnterrichtsbesuchParticipant>): string => mitStunde(p?.name, p?.stunde);
const stunden = (a: Lesbar<WeihnachtsfeierDetails>): string =>
    wahlText({ is_single_hour: a.is_single_hour ?? false, single_hour: a.single_hour ?? '', start_hour: a.start_hour ?? '', end_hour: a.end_hour ?? '' });

function ausstattung(r: Lesbar<EventDetails['resources']> = {}): string {
    const laptop = { video: 'Laptop (Bild)', video_audio: 'Laptop (Bild und Ton)' }[r.laptop_audio ?? ''];
    return [
        r.chairs && `${r.chairs} Stühle`,
        r.microphones && `${r.microphones} Mikrofone`,
        r.beamer && 'Beamer',
        r.smartboard && 'Smartboard',
        laptop,
        r.other,
    ].filter(Boolean).join(', ');
}

const ausflug: Leser<WanderzettelDetails> = (a) => [
    { label: 'Zielort', wert: a.destination },
    { label: 'Zeit', wert: zeitText(a.school_hours, a.start_time, a.end_time) },
    { label: 'Verkehrsmittel', wert: a.transport },
    { label: 'Kosten', wert: a.cost && `${a.cost} €` },
    { label: 'Begleitpersonen', wert: a.companions },
    { label: 'Pädagogisches Ziel', wert: a.pedagogical_goal, lang: true },
    { label: 'Hinweise', wert: a.notes, lang: true },
];

const veranstaltung: Leser<EventDetails> = (a) => [
    { label: 'Ort', wert: a.location === 'Sonstiges' ? a.location_other : a.location },
    { label: 'Zeit', wert: zeitText(a.school_hours, a.time_start, a.time_end) },
    { label: 'Mitwirkende', wert: a.companions },
    { label: 'Presse', wert: a.press_needed && 'soll informiert werden' },
    { label: 'Ausstattung', wert: ausstattung(a.resources), lang: true },
];

const weihnachtsfeier: Leser<WeihnachtsfeierDetails> = (a) => [
    { label: 'Zeit', wert: stunden(a) },
    { label: 'Raum', wert: a.room },
];

const raumaenderung: Leser<RaumAenderungDetails> = (a) => [
    { label: 'Zeit', wert: stunden(a) },
    { label: 'Neuer Raum', wert: a.new_room_name ? `${a.new_room_name} (${a.new_room_type})` : a.new_room_type },
    { label: 'Grund', wert: a.reason, lang: true },
];

const mitteilung: Leser<PlanungMitteilungDetails> = (a) => {
    const planen = a.mitteilung_type !== 'keine_vertretung';
    const anlass = a.konferenz_details ? `${a.konferenz_type}: ${a.konferenz_details}` : a.konferenz_type;
    return [
        { label: 'Bitte', wert: planen ? 'einplanen' : 'keine Vertretung' },
        { label: 'Zeit', wert: stunden(a) },
        planen ? { label: 'Anlass', wert: anlass } : { label: 'Grund', wert: a.keine_vertretung_grund, lang: true },
    ];
};

const besuch: Leser<UnterrichtsbesuchDetails> = (a) => [
    {
        label: 'Anlass',
        wert: `${a.visit_mode === 'staatsexamen' ? 'Staatsexamen' : 'Unterrichtsbesuch'}, ${a.ub_type === 'ausserplanmaessig' ? 'außerplanmäßig' : 'regulärer Unterricht'}`,
    },
    { label: 'LiV', wert: mitStunde(a.liv_name, a.liv?.stunde) },
    { label: 'Zeit', wert: stundenText(a.ub_stunde) },
    { label: 'Unterrichtsraum', wert: a.classroom },
    { label: 'Mentorin oder Mentor', wert: person(a.mentor) },
    { label: 'Weitere Lehrkraft', wert: person(a.additional_teacher) },
    { label: 'Besprechung', wert: mitStunde(a.besprechungsraum, a.besprechung_stunde) },
    { label: 'Seminarsitzung', wert: mitStunde(a.seminarraum, a.seminar_stunde) },
    { label: 'Hausmeister und Technik', wert: a.hausmeister_informiert === 'ja' && 'sind informiert' },
    { label: 'Bemerkungen', wert: a.bemerkungen, lang: true },
];

const LESER: Record<MitFormular, Leser<object>> = {
    Tagesexkursion: ausflug,
    Veranstaltung: veranstaltung,
    Weihnachtsfeier: weihnachtsfeier,
    Raumänderung: raumaenderung,
    'Mitteilung an die Planung': mitteilung,
    Unterrichtsbesuch: besuch,
};

/** Die gespeicherten Angaben; was sich nicht lesen lässt, als leere. */
export function angabenLesen(details: string | undefined): object {
    try {
        const angaben: unknown = JSON.parse(details || '{}');
        return angaben && typeof angaben === 'object' && !Array.isArray(angaben) ? angaben : {};
    } catch {
        return {};
    }
}

export function angabenAus(antrag: Pick<Task, 'category' | 'description' | 'details'>): Angabe[] {
    const leser = Object.hasOwn(LESER, antrag.category) ? LESER[antrag.category as MitFormular] : undefined;
    const alle = [
        ...(leser && antrag.details ? leser(angabenLesen(antrag.details)) : []),
        { label: 'Beschreibung', wert: antrag.description?.trim(), lang: true },
    ];
    return alle.filter((a): a is Angabe => !!a.wert);
}
