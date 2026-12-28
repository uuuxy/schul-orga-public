/**
 * verlauf.ts – Der Verlauf eines Antrags als Schritte zum Zeichnen (ApprovalTimeline).
 *
 * Das Backend zeichnet jedes Ereignis auf, in einem Protokoll, das nur wächst (Schritt 8). Hier
 * wird es nur noch beschriftet: Was geschehen ist, steht in der Reihenfolge der Aufzeichnung da,
 * am Ende, was noch aussteht. Eingang, „Meine Anträge" und die Seite der Stellen zeigen so
 * denselben Verlauf.
 */
import { TaskStatus, istOffen } from '#lib/types/domain.ts';
import type { Ereignis, EreignisArt, Task } from '#lib/models/task.ts';

export type SchrittZustand = 'erledigt' | 'einwand' | 'offen' | 'aktuell' | 'info' | 'kommentar';

export interface VerlaufsSchritt {
    titel: string;
    text?: string;
    zeit?: string;
    zustand: SchrittZustand;
}

type Darstellung = Omit<VerlaufsSchritt, 'zeit'>;

const SCHULLEITUNG = 'Schulleitung';

/** „hat zugestimmt" oder „hat zugestimmt: Kommentar" */
const mitText = (wort: string, text?: string) => (text ? `${wort}: ${text}` : wort);

/** Beschriftung je Ereignis. `doch`: Die Schulleitung entscheidet um. */
const DARSTELLUNG: Record<EreignisArt, (e: Ereignis, doch: boolean) => Darstellung> = {
    eingereicht: () => ({ titel: 'Eingereicht', zustand: 'erledigt' }),
    angefragt: (e) => ({ titel: e.stelle ?? '', text: 'angefragt', zustand: 'info' }),
    informiert: (e) => ({ titel: e.stelle ?? '', text: 'wurde informiert', zustand: 'info' }),
    zugestimmt: (e) => ({ titel: e.stelle ?? '', text: mitText('hat zugestimmt', e.text), zustand: 'erledigt' }),
    einwand: (e) => ({ titel: e.stelle ?? '', text: e.text ? `Einwand: ${e.text}` : 'hat Einwände', zustand: 'einwand' }),
    stelle_entfernt: (e) => ({ titel: e.stelle ?? '', text: 'nicht mehr beteiligt', zustand: 'info' }),
    geaendert: (e) => (e.von ? { titel: e.von, text: mitText('geändert', e.text), zustand: 'info' } : { titel: 'Geändert', text: e.text, zustand: 'info' }),
    genehmigt: (e, doch) => ({ titel: SCHULLEITUNG, text: mitText(doch ? 'doch genehmigt' : 'genehmigt', e.text), zustand: 'erledigt' }),
    abgelehnt: (e, doch) => ({ titel: SCHULLEITUNG, text: mitText(doch ? 'doch abgelehnt' : 'abgelehnt', e.text), zustand: 'einwand' }),
    wieder_geoeffnet: () => ({ titel: SCHULLEITUNG, text: 'wieder geöffnet', zustand: 'info' }),
    zurueckgezogen: () => ({ titel: 'Zurückgezogen', text: 'von der Lehrkraft', zustand: 'info' }),
    kommentar: (e) => ({ titel: e.von ?? SCHULLEITUNG, text: mitText('Kommentar', e.text), zustand: 'kommentar' }),
};

const ANTWORT: EreignisArt[] = ['zugestimmt', 'einwand', 'stelle_entfernt'];

/** Je Stelle, die noch antworten müsste, die Stelle ihrer letzten Anfrage im Verlauf. */
function offeneAnfragen(verlauf: Ereignis[]): Set<number> {
    const letzte = new Map<string, number>();
    verlauf.forEach((e, i) => {
        if (!e.stelle) return;
        if (e.art === 'angefragt') letzte.set(e.stelle, i);
        else if (ANTWORT.includes(e.art)) letzte.delete(e.stelle);
    });
    return new Set(letzte.values());
}

/**
 * Der Weg eines Antrags: alles, was geschehen ist, dann was aussteht. Eine Anfrage, auf die
 * noch keine Antwort kam, ist offen, solange nicht entschieden ist, danach nicht mehr nötig.
 */
export function buildTimeline(task: Pick<Task, 'status' | 'verlauf'>): VerlaufsSchritt[] {
    const verlauf = task.verlauf ?? [];
    const unentschieden = istOffen(task);
    const offen = offeneAnfragen(verlauf);
    let entschieden = false;

    const schritte = verlauf.map((e, i): VerlaufsSchritt => {
        const schritt: VerlaufsSchritt = { ...DARSTELLUNG[e.art](e, entschieden), zeit: e.zeit };
        if (e.art === 'genehmigt' || e.art === 'abgelehnt') entschieden = true;
        if (e.art === 'wieder_geoeffnet') entschieden = false;
        if (offen.has(i)) {
            schritt.text = unentschieden ? 'angefragt, Antwort steht aus' : 'angefragt, Antwort nicht mehr nötig';
            schritt.zustand = unentschieden ? 'offen' : 'info';
        }
        return schritt;
    });

    if (task.status === TaskStatus.PendingApproval) {
        schritte.push({ titel: SCHULLEITUNG, text: 'entscheidet, sobald alle Stellen geantwortet haben', zustand: 'offen' });
    } else if (task.status === TaskStatus.Open) {
        schritte.push({ titel: SCHULLEITUNG, text: 'Entscheidung ausstehend', zustand: 'aktuell' });
    }
    return schritte;
}

const SCHLUSS: EreignisArt[] = ['genehmigt', 'abgelehnt', 'zurueckgezogen'];

/** Für Listen, wenn entschieden ist: die letzte Entscheidung mit ihrer Begründung und was danach kam. */
export function abDerEntscheidung(task: Pick<Task, 'status' | 'verlauf'>): VerlaufsSchritt[] {
    const ab = (task.verlauf ?? []).findLastIndex((e) => SCHLUSS.includes(e.art));
    return buildTimeline(task).slice(Math.max(ab, 0));
}
