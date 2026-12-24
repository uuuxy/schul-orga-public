/**
 * task.details.ts – was die Formulare der Antragsarten abfragen und als Angaben speichern. Datum
 * und Klasse gehören nicht dazu, sie stehen am Antrag selbst (due_date, class).
 */

export interface WanderzettelDetails {
    destination: string;
    cost: string;
    start_time: string;
    end_time: string;
    school_hours: string;
    transport: string;
    companions: string;
    pedagogical_goal: string;
    notes: string;
}

export const EMPTY_WANDERZETTEL: WanderzettelDetails = {
    destination: '',
    cost: '',
    start_time: '',
    end_time: '',
    school_hours: '',
    transport: '',
    companions: '',
    pedagogical_goal: '',
    notes: '',
};

export interface EventDetails {
    time_start: string;
    time_end: string;
    school_hours: string;
    location: string;
    location_other: string;
    resources: {
        chairs: string | number; // Zahlenfelder liefern Zahlen, leer einen leeren Text
        microphones: string | number;
        beamer: boolean;
        laptop_audio: string; // 'none', 'video', 'video_audio'
        smartboard: boolean;
        other: string;
    };
    press_needed: boolean;
    companions: string;
}

export const EMPTY_EVENT_DETAILS: EventDetails = {
    time_start: '',
    time_end: '',
    school_hours: '',
    location: '',
    location_other: '',
    resources: {
        chairs: '',
        microphones: '',
        beamer: false,
        laptop_audio: 'none',
        smartboard: false,
        other: ''
    },
    press_needed: false,
    companions: ''
};

export interface WeihnachtsfeierDetails {
    is_single_hour: boolean; // true = einzelne Stunde, false = von-bis
    single_hour: string; // in der ... Stunde
    start_hour: string; // von der ... Stunde
    end_hour: string; // bis zur ... Stunde
    room: string; // Klassenraum oder anderer Raum
}

export const EMPTY_WEIHNACHTSFEIER: WeihnachtsfeierDetails = {
    is_single_hour: true,
    single_hour: '',
    start_hour: '',
    end_hour: '',
    room: ''
};

// Raumänderung
export interface RaumAenderungDetails {
    is_single_hour: boolean;
    single_hour: string;
    start_hour: string;
    end_hour: string;
    new_room_type: 'Klassenraum' | 'Fachraum';
    new_room_name: string;
    reason: string;
}

export const EMPTY_RAUM_AENDERUNG: RaumAenderungDetails = {
    is_single_hour: true,
    single_hour: '',
    start_hour: '',
    end_hour: '',
    new_room_type: 'Klassenraum',
    new_room_name: '',
    reason: ''
};

// Mitteilung an die Planung
export type PlanungMitteilungType = 'bitte_planen' | 'keine_vertretung';
export type KonferenzType = 'Notenkonferenz' | 'Klassenkonferenz' | 'Fachkonferenz' | 'Stufenkonferenz' | 'Teamsitzung' | 'Sonstiges';

export interface PlanungMitteilungDetails {
    mitteilung_type: PlanungMitteilungType;
    is_single_hour: boolean;
    single_hour: string;
    start_hour: string;
    end_hour: string;
    // Bitte planen Sie mich
    konferenz_type: KonferenzType;
    konferenz_details: string; // z. B. „7b“ bei der Klassenkonferenz
    // Keine Vertretung
    keine_vertretung_grund: string;
}

export const EMPTY_PLANUNG_MITTEILUNG: PlanungMitteilungDetails = {
    mitteilung_type: 'bitte_planen',
    is_single_hour: true,
    single_hour: '',
    start_hour: '',
    end_hour: '',
    konferenz_type: 'Notenkonferenz',
    konferenz_details: '',
    keine_vertretung_grund: ''
};

// Unterrichtsbesuch
export type UnterrichtsbesuchType = 'regulaer' | 'ausserplanmaessig';
export type UnterrichtsbesuchVisitMode = 'unterrichtsbesuch' | 'staatsexamen';

export interface UnterrichtsbesuchParticipant {
    name: string;
    stunde: string;
}

export interface UnterrichtsbesuchDetails {
    ub_type: UnterrichtsbesuchType;
    visit_mode: UnterrichtsbesuchVisitMode;
    liv_name: string;
    classroom: string;
    ub_stunde: string;
    // Participants
    liv: UnterrichtsbesuchParticipant;
    mentor: UnterrichtsbesuchParticipant;
    additional_teacher: UnterrichtsbesuchParticipant;
    // Besprechungsraum
    besprechungsraum: string;
    besprechung_stunde: string;
    // Seminarsitzung
    seminarraum: string;
    seminar_stunde: string;
    // Organisation
    hausmeister_informiert: 'ja' | 'nicht_noetig';
    bemerkungen: string;
    // Bestätigungen (Pflicht)
    classes_informed: boolean;
    colleagues_informed: boolean;
}

export const EMPTY_UNTERRICHTSBESUCH: UnterrichtsbesuchDetails = {
    ub_type: 'regulaer',
    visit_mode: 'unterrichtsbesuch',
    liv_name: '',
    classroom: '',
    ub_stunde: '',
    liv: { name: '', stunde: '' },
    mentor: { name: '', stunde: '' },
    additional_teacher: { name: '', stunde: '' },
    besprechungsraum: '',
    besprechung_stunde: '',
    seminarraum: '',
    seminar_stunde: '',
    hausmeister_informiert: 'nicht_noetig',
    bemerkungen: '',
    classes_informed: false,
    colleagues_informed: false
};
