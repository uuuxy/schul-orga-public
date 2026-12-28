// Erzeugt aus den Go-Strukturen des Servers von backend/internal/qualitaet/schnittstelle_test.go.
// Nicht von Hand ändern.

/** Abfrage der Einsatzwünsche eines Schuljahres. Ohne Frist wurde sie nie gestartet. */
export interface Abfrage {
    school_year: string;
    laeuft: boolean;
    frist: string | null;
}

export interface Ablauf {
    school_year: string;
    klassen: number;
    kurse: number;
    lehrkraefte: LehrkraftMitAngaben[];
    abfrage: Abfrage;
    stunden_bedarf: number;
    stunden_verteilt: number;
    zuteilungen: number;
    veroeffentlicht_am: string | null;
    folgejahr: string;
    folgejahr_klassen: number;
}

export interface Aehnliche {
    similar_tasks: AntragOhneInternes[];
}

/** FormularDTO ist ein Antrag, wie ihn das Formular zum Bearbeiten braucht: die Angaben samt Bestätigungen und Anhängen, ohne Verlauf, Beteiligte und Notizen. Nur für wen ihn bearbeiten darf (RechtBearbeiten), also Lehrkraft und Schulleitung. */
export interface AntragFormular {
    id: number;
    category: string;
    title: string;
    description: string;
    class: string;
    due_date?: string;
    details: string;
    teacher_code: string;
    requestor_email: string;
    schedule_matched: boolean;
    compliance_verified: boolean;
    attachments: Attachment[];
    /** Fassung zählt, wie oft der Antrag geändert wurde. Das Formular schickt sie beim Speichern zurück: Hat ihn inzwischen jemand anderes geändert, passt sie nicht mehr (ErrInzwischenAnders). */
    fassung: number;
}

/** BeteiligtenTaskDTO ist ein Antrag aus Sicht der Beteiligten: der Lehrkraft, die ihn gestellt hat („Meine Anträge"), und der Stellen, die er betrifft (Link aus der Mail). Alle sehen denselben Verlauf (Entscheidung vom 09.11.2026), mit Einwänden und Begründungen, dazu das Kürzel der Lehrkraft und die Anhänge, aber keine Adressen (Ereignis.Wer wird nicht ausgeliefert) und keine internen Notizen. */
export interface AntragFuerBeteiligte extends AntragOhneInternes {
    teacher_code: string;
    attachments: Attachment[];
    decision_at?: string;
    verlauf: Ereignis[];
    /** Beteiligung: nur für eine Stelle, ihre eigene (Link aus der Mail, „Meine Freigaben“). */
    beteiligung?: Beteiligung;
    /** Darf: was die Person an ihm darf (RechteAmAntrag), etwa zurückziehen oder antworten. */
    darf: Recht[];
}

/** PublicTaskDTO ist die sichere, bereinigte Darstellung einer Aufgabe für öffentliche Endpunkte wie Tracking-Links. SICHERHEIT: Diese Struktur schließt sensible Felder wie Interne Notizen, Lehrerkürzel und Antragsteller-E-Mail explizit aus. */
export interface AntragOhneInternes {
    id: number;
    title: string;
    /** Benötigt für generische Details in der UI */
    description: string;
    status: TaskStatus;
    category: string;
    class: string;
    due_date?: string;
    created_at: string;
    /** Benötigt für das Status-Grid */
    details: string;
    /** Benötigt für Feedback bei Ablehnung */
    rejection_reason?: string;
}

export interface Antragsliste {
    data: Task[];
    meta: PaginationMeta;
    counts: Record<string, number>;
}

/** Attachment repräsentiert eine zu einer Aufgabe hochgeladene Datei. */
export interface Attachment {
    id: number;
    task_id: number;
    filename: string;
    /** holt die Datei, für alle, die den Antrag sehen dürfen */
    url: string;
    file_type: string;
    created_at: string;
}

export interface AuthCheckResponse {
    /** Zweigleitung: leitet oder vertritt einen Zweig (Einstellungen → Abteilungen), sieht also „Mein Zweig“. */
    zweigleitung?: boolean;
    authenticated: boolean;
    role?: string;
    email?: string;
    kuerzel?: string;
    /** Domain der Schuladressen (MAIL_DOMAIN), steht auf der Anmeldeseite hinter dem Namen. */
    domain?: string;
}

/** BeteiligungDTO ist, was eine Stelle über ihre eigene Beteiligung erfährt: als welche Stelle sie gefragt ist, ob sie zustimmen muss (PendingApproval) oder ihn nur zur Kenntnis bekommt (Notified), und ihre Antwort (Approved: zugestimmt, Rejected: Einwand). */
export interface Beteiligung {
    id: number;
    stelle: string;
    status: TaskStatus;
    kommentar?: string;
    beantwortet?: string;
}

/** Category gruppiert Aufgaben mit einer Bezeichnung und einer Farbe. */
export interface Category {
    id: number;
    name: string;
    color: string;
    /** Stellen: die Stellen (departments.id), die ein Antrag dieser Kategorie von Anfang an braucht (Regeln je Kategorie, Schritt 8). */
    stellen?: string[];
    /** Schultermin: Anträge dieser Kategorie kommen in den Kalender-Export (genehmigte), unter „Termine nach Zweig“ und in die Übersicht der Zweigleitung. */
    schultermin: boolean;
    /** EigenesFormular: Name und Kategorie bleiben, wie sie sind (HatFormular). */
    eigenes_formular: boolean;
}

/** Class ist eine Schulklasse oder, in der Oberstufe, eine Spalte mit Kursen (oberstufe.go). */
export interface Class {
    id: number;
    name: string;
    grade_level: number;
    school_type: string;
}

/** Department represents a school branch or department */
export interface Department {
    /** internal key (unterstufe) */
    id: string;
    /** display name (Unterstufe) */
    name: string;
    /** email for approvals */
    manager_email: string;
    /** optional description */
    description: string;
    /** Art: „stelle“ (an Anträgen beteiligt) oder „zweig“ (sagt, wer für welche Klassen die Zweigleitung ist). */
    art: string;
    /** ZurKenntnis: Die Stelle bekommt Anträge zur Kenntnis, statt zustimmen zu müssen. */
    zur_kenntnis: boolean;
    /** Vertretung: bekommt dieselben Mails wie die Person (ManagerEmail) und kann für die Stelle antworten. */
    vertretung_email: string;
}

/** Eingereicht: der gespeicherte Antrag. Bekannt ist er, wenn ihn dieselbe Einreichung schon einmal brachte und nur die Antwort verloren ging (domain.ErrSchonEingereicht). */
export interface Eingereicht {
    id: number;
    bekannt: boolean;
}

/** Einsatzwuensche: alles, was eine Lehrkraft außer ihren Wünschen in der Matrix angibt. */
export interface Einsatzwuensche extends LehrkraftStunden, Sonstiges {
    abgegeben_am: string | null;
}

/** Ereignis ist ein Eintrag im Verlauf eines Antrags. Der Verlauf wird nur ergänzt: Was einmal geschehen ist, bleibt stehen, auch wenn der Antrag wieder geöffnet, umentschieden oder eine Stelle herausgenommen wird. Wer gehandelt hat, wird festgehalten, aber nicht ausgeliefert. */
export interface Ereignis {
    art: EreignisArt;
    /** die beteiligte Stelle, bei Ereignissen einer Stelle */
    stelle?: string;
    /** Kommentar, Einwand, Begründung, was geändert wurde */
    text?: string;
    /** leer nur bei Altdaten ohne Zeitpunkt */
    zeit?: string;
    /** Von: bei einer Änderung und einem Kommentar, von wem sie kommen (Lehrkraft, Schulleitung oder der Name der Stelle), ausgeliefert statt der Adresse. */
    von?: string;
}

/** EreignisArt sagt, was an einem Antrag geschehen ist. */
export type EreignisArt = "eingereicht" | "angefragt" | "informiert" | "zugestimmt" | "einwand" | "stelle_entfernt" | "geaendert" | "genehmigt" | "abgelehnt" | "wieder_geoeffnet" | "zurueckgezogen" | "kommentar";

/** Fachstunden: So viele Stunden in der Woche hat ein Fach. Bei 0 hat es der Jahrgang nicht. */
export interface Fachstunden {
    subject_id: string;
    fach: string;
    stunden: number;
}

export interface Faecherimport {
    lehrkraefte: number;
    zuordnungen: number;
    /** Unbekannt: Fächer aus der Tabelle, die es in der Planung nicht gibt. */
    unbekannt: string[];
    /** Neu: Kürzel, die es im Kollegium noch nicht gab. Sie stehen dort jetzt ohne Adresse. */
    neu: string[];
}

/** weiterfuehren: eine Klasse aus dem Vorjahr und die Klasse, die daraus geworden ist. */
export interface Folgeklasse {
    fach_id: string;
    fach: string;
    klasse_alt: string;
    klasse_id: number;
    klasse: string;
}

/** Fortschreibung: was „Klassen fortschreiben“ im nächsten Schuljahr angelegt hat. */
export interface Fortschreibung {
    school_year: string;
    klassen: number;
    kurse: number;
    zuteilungen: number;
    /** Ausgelassen: Zuteilungen ohne Platz im neuen Jahr (Klasse läuft aus, fehlt oder ist vergeben). */
    ausgelassen: number;
}

/** GeaenderteLehrkraft: die neuen Angaben und, wenn es ein anderes wird, das bisherige Kürzel. */
export interface GeaenderteLehrkraft extends Lehrkraft {
    kuerzel_bisher?: string;
}

/** Klassengruppe: die Klassen eines Jahrgangs in einem Zweig, etwa 5g1 bis 5g6, und die Stunden, die jede von ihnen in jedem Fach hat. */
export interface Klassengruppe {
    jahrgang: number;
    zweig: string;
    klassen: string[];
    stunden: Fachstunden[];
}

export interface Klassenliste {
    gruppen: Klassengruppe[];
    oberstufe: Kursjahrgang[];
    /** Vorjahr und wie viele Klassen es hat: Aus ihm lassen sich die Klassen fortschreiben. */
    vorjahr: string;
    vorjahr_klassen: number;
}

/** Kollegiumsabgleich: was der Import einer Liste ändert. */
export interface Kollegiumsabgleich {
    neu: Lehrkraft[];
    geaendert: GeaenderteLehrkraft[];
    entfernt: Lehrkraft[];
    unveraendert: number;
}

/** abgleichAntwort: die Änderungen und wie viele Zeilen der Datei keine Lehrkraft nennen. */
export interface Kollegiumsimport extends Kollegiumsabgleich {
    ausgelassen: number;
}

/** Kursjahrgang: E-Phase (11), Q1/Q2 (12) oder Q3/Q4 (13) mit den Kursen jedes Fachs. */
export interface Kursjahrgang {
    jahrgang: number;
    kurse: Kurszahl[];
}

/** Kurszahl: wie viele Kurse ein Fach in einem Jahrgang hat. Kurse sind in der Q-Phase die Grundkurse, beim Tutorium die Tutorien; Stunden hat jeder von ihnen, ein Leistungskurs immer fünf. */
export interface Kurszahl {
    subject_id: string;
    fach: string;
    kurse: number;
    leistungskurse: number;
    stunden: number;
}

/** Lehrkraft: wer zum Kollegium gehört, mit Adresse und Kürzel, beides einmalig. Eingetragen wird sie unter Einstellungen → Lehrkräfte. Wer sich nur anmeldet (Sekretariat, Hausmeister), ist keine. */
export interface Lehrkraft {
    id: number;
    /** Leer, solange nur der Import der Fächer sie kennt: Er nennt Kürzel, keine Adressen. */
    email: string;
    kuerzel: string;
    vorname: string;
    nachname: string;
}

/** Planungslehrkraft: eine Lehrkraft in der Planung, mit ihren Fächern und dem, was sie für das Schuljahr angegeben hat. */
export interface LehrkraftMitAngaben extends Lehrkraft, Einsatzwuensche {
    faecher: string[];
}

/** LehrkraftStunden: was eine Lehrkraft für ein Schuljahr zu ihren Stunden angibt. Das Deputat fehlt (nil), solange sie es nicht angegeben hat. Grund ist der Freitext zur Reduzierung. */
export interface LehrkraftStunden {
    deputat: number | null;
    reduzierung: number;
    grund: string;
}

/** Mailstau: wie viele Mails liegen geblieben sind und seit wann. Läuft der Versand, sind es null. */
export interface Mailstau {
    anzahl: number;
    seit: string | null;
}

/** MatrixData fasst alle notwendigen Daten für die Matrix zusammen. StundenJeZelle kommt aus der einen Stundenquelle (Paket stunden): „Klassen-ID-Fach“ → Wochenstunden. Stundentafel und Kurse bleiben im Server, sonst rechnete die Oberfläche daraus ein zweites Mal. */
export interface MatrixData {
    classes: Class[];
    subjects: Subject[];
    stunden_je_zelle: Record<string, number>;
}

export interface MeinUnterricht {
    /** SchoolYear ist leer, solange keine Planung veröffentlicht ist. */
    school_year: string;
    unterricht: Unterrichtszeile[];
    summe: number;
    soll: number | null;
}

export interface MeineEinsatzwuensche extends Einsatzwuensche {
    soll: number | null;
}

/** OffeneZelle: ein Fach in einer Klasse, das noch niemand hat, und wer dafür infrage kommt. */
export interface OffeneZelle {
    class_id: number;
    subject_id: string;
    kuerzel: string[];
}

/** PaginationMeta enthält Paginierungs-Metadaten für Listenantworten */
export interface PaginationMeta {
    current_page: number;
    last_page: number;
    per_page: number;
    total_items: number;
}

/** phasenstand: was jede Person über die Planung wissen darf, ohne Personenbezug. */
export interface Phasenstand extends Abfrage {
    /** Veroeffentlicht: das jüngste Schuljahr mit veröffentlichter Planung, sonst leer. */
    veroeffentlicht: string;
}

export interface Planungslehrkraft extends LehrkraftMitAngaben {
    /** Soll fehlt (null), solange die Lehrkraft kein Deputat angegeben hat. */
    soll: number | null;
}

/** Recht ist etwas, das jemand an einem Antrag tun darf. */
export type Recht = "sehen" | "intern" | "kommentieren" | "bearbeiten" | "entscheiden" | "beteiligen" | "archivieren" | "zurueckziehen" | "antworten";

/** sammelantwort: wie viele Anträge sich geändert haben, und welche so bleiben, weil sie inzwischen anders dastehen. */
export interface Sammelantwort {
    updated: number;
    anders: number[];
}

/** Sonstiges: die übrigen Angaben der Einsatzwünsche. Hinweis liest nur die Schulleitung, dort stehen auch Ausschlüsse („bitte nicht die 7b“), nie in der Matrix (docs/OFFEN.md). */
export interface Sonstiges {
    /** „Fortsetzung“, „Neu“, „Keine“ oder leer */
    klassenleitung: string;
    ags: string;
    aufsichten: string;
    /** Wünsche zum Stundenplan, etwa ein freier Tag */
    stundenplan: string;
    hinweis: string;
}

/** Stelle: wen die Schulleitung beteiligen kann. Rolle ist der Name am Antrag, bei einem Zweig „Zweigleitung Gymnasium“. */
export interface Stelle extends Department {
    rolle: string;
}

/** Subject ist ein Unterrichtsfach oder eine Sonderrolle wie die Klassenleitung. */
export interface Subject {
    id: string;
    name: string;
    is_special_role: boolean;
}

/** Task beschreibt einen von einer Lehrkraft eingereichten Antrag. */
export interface Task {
    id: number;
    title: string;
    description: string;
    /** mehrere mit Komma: „7G, 7R“ */
    class: string;
    teacher_code: string;
    category: string;
    requestor_email: string;
    status: TaskStatus;
    due_date: string | null;
    created_at: string;
    decision_at?: string;
    details?: string;
    schedule_matched: boolean;
    compliance_verified: boolean;
    rejection_reason?: string;
    archived_at?: string;
    internal_notes?: string;
    /** nur beim Einreichen, siehe domain.ErrSchonEingereicht */
    einreichung?: string;
    /** nur beim Ändern, siehe FormularDTO */
    fassung?: number;
    pending_approvals: number;
    calendar_exported_at?: string;
    approvals?: TaskApproval[];
    verlauf?: Ereignis[];
    attachments?: Attachment[];
    /** Darf: was die Person, die ihn abruft, an ihm darf (domain.RechteAmAntrag). */
    darf?: Recht[];
}

/** TaskApproval repräsentiert einen sekundären Genehmigungsschritt (z.B. Hausmeister, IT). */
export interface TaskApproval {
    id: number;
    task_id: number;
    role: string;
    email: string;
    /** bekommt dieselben Mails, kann antworten */
    vertretung?: string;
    status: TaskStatus;
    created_at: string;
    resolved_at?: string;
    comment?: string;
    /** MailAbgelehnt: Die letzte Mail an die Person kam nicht an, die Adresse stimmt wohl nicht. */
    mail_abgelehnt?: boolean;
}

/** TaskStatus repräsentiert den Lebenszyklus-Zustand eines Antrags. */
export type TaskStatus = "Open" | "Approved" | "Rejected" | "PendingApproval" | "Notified" | "Withdrawn";

/** Schultermin ist ein Antrag einer Kategorie mit Schulterminen, wie ihn die Zweigleitung sieht: was, wann, welche Klassen und wer verantwortlich ist, ohne Notizen, Adressen und Beteiligungen. */
export interface Termin {
    id: number;
    title: string;
    category: string;
    /** leer: die ganze Schule */
    class: string;
    due_date: string;
    status: TaskStatus;
    teacher_code: string;
    begleitung: string;
    /** zu denen die Klassen gehören */
    zweige: string[];
}

export interface Unterrichtszeile {
    klasse: string;
    fach: string;
    stunden: number;
}

/** versandAntwort: wie viele Mails unterwegs sind. */
export interface Versand {
    gesendet: number;
}

/** Vorschlag: was der automatische Vorschlag zuteilt und was er offen lässt (stunden.Vorschlagen). Gespeichert wird davon nichts, bevor ihn die Schulleitung übernimmt. */
export interface Vorschlag {
    zuteilungen: Zuteilung[];
    /** mehrere wünschen es sich gleich stark */
    konflikte: OffeneZelle[];
    /** wer es sich wünscht, hat seine Stunden schon */
    voll: OffeneZelle[];
    /** niemand wünscht es sich */
    luecken: OffeneZelle[];
}

/** Wish: Eine Lehrkraft möchte ein Fach in einer Klasse unterrichten, mit einer von drei Stufen (1 „Sehr gern“ bis 3 „Wenn nötig“). */
export interface Wish {
    id: number;
    user_id: number;
    user_kuerzel: string;
    class_id: number;
    subject_id: string;
    priority: number;
    school_year: string;
}

/** Zuteilung sagt, dass eine Lehrkraft ein Fach in einer Klasse unterrichtet. Sie ist unabhängig vom Wunsch: Es gibt Zuteilungen ohne Wunsch, und eine Zuteilung verändert keinen Wunsch. Lehrkräfte sehen Zuteilungen erst, wenn die Planung veröffentlicht ist. */
export interface Zuteilung {
    id: number;
    school_year: string;
    class_id: number;
    subject_id: string;
    user_id: number;
    user_kuerzel: string;
    herkunft: string;
    created_at: string;
}

export interface Zweig {
    id: string;
    name: string;
}

export interface Zweigtermine {
    zweige: Zweig[];
    termine: Termin[];
}
