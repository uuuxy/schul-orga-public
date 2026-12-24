/**
 * filter.ts – die Filter der Antragsliste: was zur Wahl steht und was der Server daraus bekommt.
 */
import type { TaskFilterParams } from '#lib/api/taskService.ts';
import { STATUS_LABELS, type Category } from '#lib/models/task.ts';
import { TaskStatus } from '#lib/types/domain.ts';
import { formatDateDE, todayISO } from '#lib/utils/taskDate.ts';

/** Laufendes und Archiv sind dieselbe Liste; so heißen auch die Zahlen vom Server. */
export const ALLE = 'All';
export const ARCHIV = 'Archiv';

export type Zeitraum = 'jeder' | 'heute' | 'woche' | 'naechste' | 'eigener';
export type Sortierung = 'termin' | 'termin_ab' | 'eingang' | 'eingang_ab';

export interface Antragsfilter {
    status: string;
    suche: string;
    kategorie: string;
    zeitraum: Zeitraum;
    /** Nur beim eigenen Zeitraum, JJJJ-MM-TT; eines von beiden darf leer sein. */
    von: string;
    bis: string;
    sortierung: Sortierung;
}

export const OHNE_FILTER: Antragsfilter = {
    status: ALLE, suche: '', kategorie: '', zeitraum: 'jeder', von: '', bis: '', sortierung: 'termin',
};

interface Option<T extends string = string> {
    value: T;
    label: string;
}

const STATUS = [TaskStatus.Open, TaskStatus.PendingApproval, TaskStatus.Approved, TaskStatus.Rejected];

/** „In Abstimmung (3)“ */
export function statusOptionen(zahlen: Record<string, number>): Option[] {
    const mitZahl = (value: string, label: string) => ({ value, label: zahlen[value] ? `${label} (${zahlen[value]})` : label });
    return [
        { value: ALLE, label: 'Alle laufenden' },
        ...STATUS.map((s) => mitZahl(s, STATUS_LABELS[s])),
        mitZahl(ARCHIV, 'Archiv'),
    ];
}

export function kategorieOptionen(kategorien: Category[]): Option[] {
    return [{ value: '', label: 'Alle Arten' }, ...kategorien.map((k) => ({ value: k.name, label: k.name }))];
}

export const SORTIERUNGEN: Option<Sortierung>[] = [
    { value: 'termin', label: 'Frühester Termin zuerst' },
    { value: 'termin_ab', label: 'Spätester Termin zuerst' },
    { value: 'eingang_ab', label: 'Neueste zuerst' },
    { value: 'eingang', label: 'Älteste zuerst' },
];

/** Der Eintrag, der den Dialog öffnet, statt selbst zu filtern. */
export const WAEHLEN = 'waehlen';
export type Zeitraumwahl = Zeitraum | typeof WAEHLEN;

export function zeitraumOptionen(filter: Pick<Antragsfilter, 'zeitraum' | 'von' | 'bis'>): Option<Zeitraumwahl>[] {
    return [
        { value: 'jeder', label: 'Jeder Termin' },
        { value: 'heute', label: 'Heute' },
        { value: 'woche', label: 'Diese Woche' },
        { value: 'naechste', label: 'Nächste Woche' },
        ...(filter.zeitraum === 'eigener' ? [{ value: 'eigener' as const, label: spanne(filter.von, filter.bis) }] : []),
        { value: WAEHLEN, label: 'Zeitraum wählen …' },
    ];
}

function spanne(von: string, bis: string): string {
    if (von && bis) return von === bis ? formatDateDE(von) : `${formatDateDE(von)} – ${formatDateDE(bis)}`;
    return von ? `ab ${formatDateDE(von)}` : `bis ${formatDateDE(bis)}`;
}

/** Erster und letzter Tag; die Woche beginnt am Montag. */
function grenzen(filter: Antragsfilter, heute: Date): { von: string; bis: string } {
    const tag = (abstand: number) => todayISO(new Date(heute.getFullYear(), heute.getMonth(), heute.getDate() + abstand));
    const montag = -((heute.getDay() + 6) % 7);
    switch (filter.zeitraum) {
        case 'heute':
            return { von: tag(0), bis: tag(0) };
        case 'woche':
            return { von: tag(montag), bis: tag(montag + 6) };
        case 'naechste':
            return { von: tag(montag + 7), bis: tag(montag + 13) };
        case 'eigener':
            return { von: filter.von, bis: filter.bis };
        default:
            return { von: '', bis: '' };
    }
}

/** Schränkt außer „Laufendes oder Archiv“ und der Reihenfolge etwas die Liste ein? */
export const schraenktEin = (f: Antragsfilter): boolean =>
    ![ALLE, ARCHIV].includes(f.status) || !!f.suche.trim() || !!f.kategorie || f.zeitraum !== 'jeder';

export function abfrageAus(filter: Antragsfilter, heute = new Date()): TaskFilterParams {
    const { von, bis } = grenzen(filter, heute);
    const imArchiv = filter.status === ARCHIV;
    return {
        archiv: imArchiv,
        status: imArchiv || filter.status === ALLE ? undefined : filter.status,
        q: filter.suche.trim(),
        category: filter.kategorie,
        date_from: von,
        date_to: bis,
        sort_by: filter.sortierung.startsWith('termin') ? 'due_date' : 'created_at',
        sort_order: filter.sortierung.endsWith('_ab') ? 'desc' : 'asc',
    };
}
