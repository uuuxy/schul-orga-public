/**
 * planung.ts – die Jahresplanung: Stand, Matrix, die eigenen Einsatzwünsche und die Schritte der
 * Schulleitung. Den Stand sieht jede angemeldete Person, die eigenen Seiten, wer zum Kollegium
 * gehört; alles ab „lehrkraefte“ ist der Schulleitung vorbehalten.
 */
import type {
    Ablauf, Fachstunden, Faecherimport, Folgeklasse, Fortschreibung, Klassenliste, Kursjahrgang, LehrkraftStunden, MatrixData, MeineEinsatzwuensche,
    MeinUnterricht, Phasenstand, Planungslehrkraft, Sonstiges, Subject, Versand, Vorschlag, Wish, Zuteilung,
} from '#lib/models/api.gen.ts'
import { alsFormular, API_BASE, apiClient } from './client'

export interface Einladung { frist: string; text: string; testmodus: boolean }

const mitJahr = (pfad: string, jahr: string) => `/planung/${pfad}?year=${encodeURIComponent(jahr)}`

export const planung = {
    /** Ohne Schuljahr gilt das, für das gerade geplant wird. */
    phasenstand: () => apiClient.get<Phasenstand>('/planung/stand'),
    matrix: (jahr: string) => apiClient.get<MatrixData>(mitJahr('matrix', jahr)),
    wuensche: (jahr: string) => apiClient.get<Wish[]>(mitJahr('wuensche', jahr)),

    // Meine Einsatzwünsche: Wer es ist, sagt die Anmeldung.
    meineFaecher: () => apiClient.get<Subject[]>('/planung/meine/faecher'),
    setzeMeineFaecher: (jahr: string, faecher: string[]) => apiClient.put('/planung/meine/faecher', { school_year: jahr, faecher }),
    wuenschen: (wunsch: Pick<Wish, 'class_id' | 'subject_id' | 'priority' | 'school_year'>) => apiClient.post<Wish>('/planung/meine/wuensche', wunsch),
    loescheWunsch: (id: number, jahr: string) => apiClient.delete(mitJahr(`meine/wuensche/${id}`, jahr)),
    meineEinsatzwuensche: (jahr: string) => apiClient.get<MeineEinsatzwuensche>(mitJahr('meine/einsatzwuensche', jahr)),
    folgeklassen: (jahr: string) => apiClient.get<Folgeklasse[]>(mitJahr('meine/weiterfuehren', jahr)),
    speichereStunden: (jahr: string, stunden: LehrkraftStunden) =>
        apiClient.put<{ soll: number | null }>('/planung/meine/stunden', { school_year: jahr, ...stunden }),
    speichereSonstiges: (jahr: string, sonstiges: Sonstiges) => apiClient.put('/planung/meine/sonstiges', { school_year: jahr, ...sonstiges }),
    gibAb: (jahr: string) => apiClient.post<{ abgegeben_am: string }>('/planung/meine/abgabe', { school_year: jahr }),
    meinUnterricht: () => apiClient.get<MeinUnterricht>('/planung/meine/unterricht'),

    lehrkraefte: (jahr: string) => apiClient.get<Planungslehrkraft[]>(mitJahr('lehrkraefte', jahr)),
    zuteilungen: (jahr: string) => apiClient.get<Zuteilung[]>(mitJahr('zuteilungen', jahr)),
    teileZu: (z: Pick<Zuteilung, 'school_year' | 'class_id' | 'subject_id' | 'user_kuerzel'>) => apiClient.post<Zuteilung>('/planung/zuteilungen', z),
    entferneZuteilung: (id: number) => apiClient.delete(`/planung/zuteilungen/${id}`),
    vorschlag: (jahr: string) => apiClient.get<Vorschlag>(mitJahr('vorschlag', jahr)),
    uebernimmVorschlag: (jahr: string) => apiClient.post<Vorschlag>('/planung/vorschlag', { school_year: jahr }),

    ablauf: (jahr: string) => apiClient.get<Ablauf>(mitJahr('ablauf', jahr)),
    klassen: (jahr: string) => apiClient.get<Klassenliste>(mitJahr('klassen', jahr)),
    /** 409, wenn wegfallende Klassen schon Wünsche oder Zuteilungen haben; trotzdem löscht sie mit.
     *  Stunden gelten ab diesem Schuljahr; ohne sie bleiben die alten. */
    setzeKlassen: (jahr: string, klassen: { jahrgang: number; zweig: string; anzahl: number; stunden?: Fachstunden[] }, trotzdem = false) =>
        apiClient.put('/planung/klassen', { school_year: jahr, ...klassen, trotzdem }),
    /** Ersetzt die Kurse eines Jahrgangs der Oberstufe; 409 wie bei den Klassen. */
    setzeKurse: (jahr: string, kurse: Kursjahrgang, trotzdem = false) => apiClient.put('/planung/kurse', { school_year: jahr, ...kurse, trotzdem }),
    klassenvorlage: (jahr: string) => apiClient.post('/planung/klassen/vorlage', { school_year: jahr }),
    importiereFaecher: (datei: File) => apiClient.post<Faecherimport>('/planung/faecher/import', alsFormular(datei)),

    starteAbfrage: (jahr: string, e: Einladung) => apiClient.post<Versand>('/planung/abfrage', { school_year: jahr, ...e }),
    setzeFrist: (jahr: string, frist: string) => apiClient.put('/planung/abfrage', { school_year: jahr, frist }),
    beendeAbfrage: (jahr: string) => apiClient.post('/planung/abfrage/beenden', { school_year: jahr }),
    erinnere: (jahr: string, text: string, testmodus: boolean) =>
        apiClient.post<Versand>('/planung/abfrage/erinnern', { school_year: jahr, text, testmodus }),

    /** Mit mail bekommt das Kollegium eine E-Mail. */
    veroeffentliche: (jahr: string, mail: boolean) => apiClient.post<Versand>('/planung/veroeffentlichen', { school_year: jahr, mail }),
    nimmZurueck: (jahr: string) => apiClient.post('/planung/zuruecknehmen', { school_year: jahr }),
    /** Legt die Klassen des Jahres eine Stufe höher im nächsten an. */
    schreibeFort: (jahr: string, zuteilungen: boolean) => apiClient.post<Fortschreibung>('/planung/fortschreiben', { school_year: jahr, zuteilungen }),

    /** Adressen zum Herunterladen. */
    einsatzwuenscheDatei: (jahr: string) => `${API_BASE}${mitJahr('einsatzwuensche', jahr)}`,
    untisDatei: (jahr: string) => `${API_BASE}${mitJahr('untis', jahr)}`,
}
