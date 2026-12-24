/**
 * inboxState.svelte.ts – Der Eingang der Schulleitung.
 *
 * Hält, was die Schulleitung entscheiden muss (Status Open, „Zur Entscheidung")
 * und was noch bei anderen Stellen liegt (PendingApproval, „In Abstimmung") –
 * je eine Anfrage, nach Termin sortiert. Die App-Hülle braucht davon nur die
 * Zahl für die Navigation, die Eingangsseite die Listen; beide melden sich mit
 * start() an, und erst wenn niemand mehr zuhört, endet das Mithören.
 */
import { taskService } from '#lib/api/taskService.ts';
import { neuLadenBei } from '#lib/api/live.svelte.ts';
import { TaskStatus } from '#lib/types/domain.ts';
import type { Task } from '#lib/models/task.ts';

// Alle: Mehr als 1000 schickt der Server nicht (api/tasks/task_read.go), und eine Schule hat selten
// mehr als ein paar Dutzend offene Anträge.
const LIMIT = 1000;

class InboxState {
    decide = $state<Task[]>([]);
    pending = $state<Task[]>([]);
    /** Zahl „Zur Entscheidung" laut Server (stimmt auch jenseits von LIMIT). */
    decideTotal = $state(0);
    loading = $state(false);
    loaded = $state(false);
    error = $state<string | null>(null);

    #zuhoerer = 0;
    #abmelden: (() => void) | null = null;
    #abbruch: AbortController | null = null;

    /** Meldet einen Zuhörer an; die Rückgabe meldet ihn wieder ab. */
    start(): () => void {
        this.#zuhoerer += 1;
        if (this.#zuhoerer === 1) {
            this.#abmelden = neuLadenBei('antraege', () => void this.refresh());
            void this.refresh();
        }
        let abgemeldet = false;
        return () => {
            if (abgemeldet) return;
            abgemeldet = true;
            this.#zuhoerer -= 1;
            if (this.#zuhoerer === 0) {
                this.#abmelden?.();
                this.#abmelden = null;
                this.#abbruch?.abort();
            }
        };
    }

    async refresh(): Promise<void> {
        this.#abbruch?.abort();
        const abbruch = new AbortController();
        this.#abbruch = abbruch;
        this.loading = true;
        try {
            const sortierung = { sort_by: 'due_date', sort_order: 'asc' };
            const [offen, abstimmung] = await Promise.all([
                taskService.list(1, LIMIT, { ...sortierung, status: TaskStatus.Open }, abbruch.signal),
                taskService.list(
                    1,
                    LIMIT,
                    { ...sortierung, status: TaskStatus.PendingApproval, skip_counts: true },
                    abbruch.signal,
                ),
            ]);
            this.decide = offen.data ?? [];
            this.pending = abstimmung.data ?? [];
            this.decideTotal = offen.counts?.[TaskStatus.Open] ?? this.decide.length;
            this.error = null;
            this.loaded = true;
        } catch {
            if (abbruch.signal.aborted) return;
            this.error = 'Der Eingang konnte nicht geladen werden.';
        } finally {
            if (this.#abbruch === abbruch) this.loading = false;
        }
    }

    /** Nach einer Entscheidung sofort aus der Liste nehmen; das Live-Ereignis
     *  lädt danach ohnehin frisch nach. */
    remove(id: number): void {
        const warOffen = this.decide.some((t) => t.id === id);
        this.decide = this.decide.filter((t) => t.id !== id);
        this.pending = this.pending.filter((t) => t.id !== id);
        if (warOffen) this.decideTotal = Math.max(0, this.decideTotal - 1);
    }
}

export const inboxState = new InboxState();
