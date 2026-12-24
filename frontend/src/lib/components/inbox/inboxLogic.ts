/**
 * inboxLogic.ts – Die reine Logik des Eingangs (ohne Svelte, getestet).
 *
 * Gruppiert nach Termin statt nach Datenfeldern: Die Frage im Eingang ist
 * „Was muss ich bis wann entscheiden?". Dazu: wer bei Anträgen in Abstimmung
 * noch fehlt und welche Stellen Einwände haben. Den Verlauf baut task/verlauf.ts.
 */
import { TaskStatus } from '#lib/types/domain.ts';
import type { Task, TaskApproval } from '#lib/models/task.ts';
import { daysUntil, getTaskDateISO } from '#lib/utils/taskDate.ts';

export type GruppenId = 'verstrichen' | 'woche' | 'spaeter' | 'ohne';

export interface InboxGruppe {
    id: GruppenId;
    titel: string;
    tasks: Task[];
}

const GRUPPEN: { id: GruppenId; titel: string }[] = [
    { id: 'verstrichen', titel: 'Termin verstrichen' },
    { id: 'woche', titel: 'Nächste 7 Tage' },
    { id: 'spaeter', titel: 'Später' },
    { id: 'ohne', titel: 'Ohne Termin' },
];

const TAG_MS = 86_400_000;

function sortierschluessel(task: Task): string {
    return getTaskDateISO(task) ?? `~${task.created_at}`;
}

/** Teilt Anträge nach ihrem Termin in Gruppen; leere Gruppen fallen weg. */
export function nachDringlichkeit(tasks: Task[], heute: Date = new Date()): InboxGruppe[] {
    const eimer: Record<GruppenId, Task[]> = { verstrichen: [], woche: [], spaeter: [], ohne: [] };
    for (const task of tasks) {
        const iso = getTaskDateISO(task);
        if (!iso) {
            eimer.ohne.push(task);
            continue;
        }
        const tage = daysUntil(iso, heute);
        eimer[tage < 0 ? 'verstrichen' : tage <= 7 ? 'woche' : 'spaeter'].push(task);
    }
    return GRUPPEN.map((g) => ({
        ...g,
        tasks: eimer[g.id].sort((a, b) => sortierschluessel(a).localeCompare(sortierschluessel(b))),
    })).filter((g) => g.tasks.length > 0);
}

function tageSeit(zeitpunkt: string, heute: Date): number {
    return Math.max(0, Math.floor((heute.getTime() - new Date(zeitpunkt).getTime()) / TAG_MS));
}

export interface Wartestand {
    /** Stellen, deren Antwort noch fehlt (ohne Doppelte). */
    stellen: string[];
    /** Tage seit der ältesten offenen Anfrage, null wenn nichts offen ist. */
    seitTagen: number | null;
}

/** Auf wen ein Antrag „In Abstimmung" noch wartet. */
export function waitingFor(task: Task, heute: Date = new Date()): Wartestand {
    const offen = (task.approvals ?? []).filter((a) => a.status === TaskStatus.PendingApproval);
    if (offen.length === 0) return { stellen: [], seitTagen: null };
    const aeltestes = offen.reduce((min, a) => (a.created_at < min ? a.created_at : min), offen[0].created_at);
    return { stellen: [...new Set(offen.map((a) => a.role))], seitTagen: tageSeit(aeltestes, heute) };
}

type MitBeteiligungen = Pick<Task, 'approvals'>;

/** Stellen, die noch antworten müssen und deren Mail nicht ankam: Ihre Adresse stimmt wohl nicht. */
export function nichtErreicht(task: MitBeteiligungen): TaskApproval[] {
    return (task.approvals ?? []).filter((a) => a.status === TaskStatus.PendingApproval && a.mail_abgelehnt);
}

/** Stellen mit Einwand, auch die Zweigleitung. Ein Einwand lehnt nicht ab, er geht an die
 *  Schulleitung zur Entscheidung (store/beteiligung.go). */
export function objections(task: MitBeteiligungen): string[] {
    return [...new Set((task.approvals ?? []).filter((a) => a.status === TaskStatus.Rejected).map((a) => a.role))];
}

/** Die Begründungen der Einwände, „Stelle: Begründung“. */
export function objectionReasons(task: MitBeteiligungen): string[] {
    return (task.approvals ?? [])
        .filter((a) => a.status === TaskStatus.Rejected && a.comment)
        .map((a) => `${a.role}: ${a.comment}`);
}

/**
 * Von wem ein Kommentar ist, auf den die Schulleitung noch nicht reagiert hat: Lehrkraft oder Stelle
 * haben zuletzt geschrieben. Eine Antwort, eine Entscheidung oder ein Kommentar danach erledigt ihn.
 */
export function neuerKommentar(task: Pick<Task, 'verlauf'>): string | null {
    const letztes = task.verlauf?.at(-1);
    return letztes?.art === 'kommentar' && letztes.von && letztes.von !== 'Schulleitung' ? letztes.von : null;
}

/** „seit heute", „seit gestern", „seit 5 Tagen" */
export function sinceLabel(tage: number): string {
    if (tage === 0) return 'seit heute';
    if (tage === 1) return 'seit gestern';
    return `seit ${tage} Tagen`;
}
