/**
 * formulararten.ts – die Antragsarten mit eigenem Formular: womit ihre Angaben beginnen und welchen
 * Titel der Antrag daraus bekommt. Alle anderen (Sonstiges, Unterrichtsgang und was die Schule selbst
 * anlegt) fragen Titel und Beschreibung ab. Die Formulare selbst stehen in form/ArtFormular.svelte,
 * wie die Angaben zu lesen sind, in utils/angaben.ts.
 */
import {
    EMPTY_EVENT_DETAILS,
    EMPTY_PLANUNG_MITTEILUNG,
    EMPTY_RAUM_AENDERUNG,
    EMPTY_UNTERRICHTSBESUCH,
    EMPTY_WANDERZETTEL,
    EMPTY_WEIHNACHTSFEIER,
    type PlanungMitteilungDetails,
    type RaumAenderungDetails,
    type UnterrichtsbesuchDetails,
    type WanderzettelDetails,
} from '#lib/models/task.ts';
import { GANZE_SCHULE } from '#lib/utils/klassen.ts';
import { wahlText } from '#lib/utils/stundenText.ts';

interface Formularart<T> {
    leer: T;
    /** Der Titel aus den Angaben; ohne fragt das Formular ihn ab. */
    titel?: (angaben: T) => string;
    /** Was als Klasse am Antrag steht, wenn keine angegeben ist. Ohne ist die Klasse Pflicht. */
    ohneKlasse?: string;
}

const art = <T>(formular: Formularart<T>) => formular;

function titelMitteilung(a: PlanungMitteilungDetails): string {
    if (a.mitteilung_type === 'keine_vertretung') return `Keine Vertretung: ${wahlText(a)}`;
    const grund = a.konferenz_details ? `${a.konferenz_type}: ${a.konferenz_details}` : a.konferenz_type;
    return `${grund} (${wahlText(a)})`;
}

function titelBesuch(a: UnterrichtsbesuchDetails): string {
    const anlass = a.visit_mode === 'staatsexamen' ? 'Staatsexamen' : 'Unterrichtsbesuch';
    return `${anlass}: ${a.liv_name}`;
}

const FORMULARARTEN = {
    Tagesexkursion: art({ leer: EMPTY_WANDERZETTEL, titel: (a: WanderzettelDetails) => `Tagesexkursion: ${a.destination}` }),
    Veranstaltung: art({ leer: EMPTY_EVENT_DETAILS, ohneKlasse: GANZE_SCHULE }),
    Weihnachtsfeier: art({ leer: EMPTY_WEIHNACHTSFEIER, titel: () => 'Weihnachtsfeier' }),
    Raumänderung: art({
        leer: EMPTY_RAUM_AENDERUNG,
        titel: (a: RaumAenderungDetails) => `Raumänderung: ${a.new_room_name || a.new_room_type}`,
    }),
    'Mitteilung an die Planung': art({ leer: EMPTY_PLANUNG_MITTEILUNG, titel: titelMitteilung, ohneKlasse: '' }),
    Unterrichtsbesuch: art({ leer: EMPTY_UNTERRICHTSBESUCH, titel: titelBesuch }),
};

export type MitFormular = keyof typeof FORMULARARTEN;

export const hatFormular = (name: string): name is MitFormular => Object.hasOwn(FORMULARARTEN, name);

/** Die Angaben gehören zur Art: Wer sie liest, hat sie aus demselben Formular. */
export const formularart = (name: string) =>
    hatFormular(name) ? (FORMULARARTEN[name] as unknown as Formularart<object>) : undefined;
