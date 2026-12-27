<!-- AntragAbschluss.svelte – Der feste untere Rand der Detailansicht: was jetzt zu tun ist.
     Offen: genehmigen oder ablehnen. Entschieden: umentscheiden oder wieder öffnen (zurück
     in den Eingang). Im Archiv: umentscheiden oder herausholen. Zurückgezogen: nur ein Hinweis. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import { STATUS_LABELS, type Task } from "#lib/models/task.ts";
    import { TaskStatus, istOffen } from "#lib/types/domain.ts";
    import { ApiError, fehlertext } from "#lib/api/errors.ts";
    import { taskService } from "#lib/api/taskService.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import EntscheidungsDialog from "#lib/components/antraege/EntscheidungsDialog.svelte";

    interface Props {
        task: Task;
        /** Nach einer Statusänderung (genehmigt, abgelehnt, wieder geöffnet). */
        ondecided: (id: number, status: TaskStatus) => void;
        /** Nach „Aus dem Archiv holen": neu laden. */
        onchanged: () => void;
    }

    let { task, ondecided, onchanged }: Props = $props();

    const hinweis = $derived.by(() => {
        if (task.status === TaskStatus.Withdrawn) return "Von der Lehrkraft zurückgezogen.";
        if (task.archived_at) return `Im Archiv · ${STATUS_LABELS[task.status]}`;
        if (task.status === TaskStatus.PendingApproval) return "Noch nicht alle Stellen haben geantwortet.";
        return istOffen(task) ? "" : STATUS_LABELS[task.status];
    });

    let entscheidung = $state<"Approved" | "Rejected" | null>(null);
    let laeuft = $state(false);

    /** Führt eine Aktion aus; geht sie schief, sagt ein Hinweis den Grund. War jemand anderes schneller
     *  (409), zeigt die Seite danach, was gilt; der Dialog bleibt offen und sagt es auch. */
    async function ausfuehren(aktion: () => Promise<void>, sonst: string): Promise<void> {
        laeuft = true;
        try {
            await aktion();
        } catch (e) {
            toastState.addToast(fehlertext(e, sonst), "error");
            if (ApiError.isConflict(e)) onchanged();
        } finally {
            laeuft = false;
        }
    }

    function entscheiden(text: string): Promise<void> {
        const status = entscheidung;
        if (!status) return Promise.resolve();
        return ausfuehren(async () => {
            await taskService.updateStatus(task, status, text || undefined);
            const wort = status === TaskStatus.Approved ? "genehmigt" : "abgelehnt";
            toastState.addToast(`„${task.title}“ ${wort}`, "success");
            entscheidung = null;
            ondecided(task.id, status);
        }, "Die Entscheidung konnte nicht gespeichert werden.");
    }

    const wiederOeffnen = () =>
        ausfuehren(async () => {
            await taskService.updateStatus(task, TaskStatus.Open);
            toastState.addToast(`„${task.title}“ liegt wieder im Eingang`, "success");
            ondecided(task.id, TaskStatus.Open);
        }, "Der Antrag konnte nicht wieder geöffnet werden.");

    const ausDemArchiv = () =>
        ausfuehren(async () => {
            await taskService.unarchive(task.id);
            toastState.addToast(`„${task.title}“ ist wieder in der Liste`, "success");
            onchanged();
        }, "Der Antrag konnte nicht aus dem Archiv geholt werden.");
</script>

<!-- Was jetzt zu tun ist: immer sichtbar am unteren Rand. Reicht die Breite nicht, rutschen die Knöpfe
     gemeinsam unter den Hinweis. -->
<footer
    class="sticky bottom-0 flex flex-wrap items-center gap-2 border-t border-outline-variant/40 bg-surface-container-low px-4 py-3 md:px-6"
>
    <p class="text-xs text-on-surface-variant">{hinweis}</p>
    <div class="ml-auto flex flex-wrap justify-end gap-2">
        {#if task.status === TaskStatus.Withdrawn}
            <!-- Zurückgezogen ist endgültig: kein Umentscheiden, kein Herausholen (der Server lehnt beides ab). -->
        {:else if task.archived_at}
            {@render umentscheiden()}
            <button type="button" class="btn-tonal" onclick={ausDemArchiv} disabled={laeuft}>
                <Icon name="unarchive" />
                Aus dem Archiv holen
            </button>
        {:else if istOffen(task)}
            <button type="button" class="btn-secondary text-error" onclick={() => (entscheidung = TaskStatus.Rejected)} disabled={laeuft}>
                <Icon name="close" />
                Ablehnen
            </button>
            <button type="button" class="btn-primary" onclick={() => (entscheidung = TaskStatus.Approved)} disabled={laeuft}>
                <Icon name="check" />
                Genehmigen
            </button>
        {:else}
            {@render umentscheiden()}
            <button type="button" class="btn-tonal" onclick={wiederOeffnen} disabled={laeuft} title="Legt den Antrag zurück in den Eingang">
                <Icon name="undo" />
                Wieder öffnen
            </button>
        {/if}
    </div>
</footer>

<!-- Eine getroffene Entscheidung umkehren (früher „Genehmigung aufheben" im Archiv). -->
{#snippet umentscheiden()}
    {#if task.status === TaskStatus.Approved}
        <button type="button" class="btn-secondary text-error" onclick={() => (entscheidung = TaskStatus.Rejected)} disabled={laeuft}>
            <Icon name="close" />
            Doch ablehnen
        </button>
    {:else if task.status === TaskStatus.Rejected}
        <button type="button" class="btn-secondary" onclick={() => (entscheidung = TaskStatus.Approved)} disabled={laeuft}>
            <Icon name="check" />
            Doch genehmigen
        </button>
    {/if}
{/snippet}

{#if entscheidung}
    <EntscheidungsDialog status={entscheidung} antraege={[task]} {laeuft} onentscheiden={entscheiden} onclose={() => (entscheidung = null)} />
{/if}
