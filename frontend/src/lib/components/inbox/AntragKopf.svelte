<!-- AntragKopf.svelte – Kopf der Detailansicht: Typ, Status, Werkzeuge (Bearbeiten, Stellen
     beteiligen, Archivieren, Drucken, Schließen), Titel und die wichtigsten Angaben auf einen Blick. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import { page } from "$app/state";
    import { fehlertext } from "#lib/api/errors.ts";
    import { taskService } from "#lib/api/taskService.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import type { Task } from "#lib/models/task.ts";
    import { formatDate } from "#lib/utils/date.ts";
    import { formatDateDE, weekdayShort } from "#lib/utils/taskDate.ts";
    import Statusplakette from "#lib/components/task/Statusplakette.svelte";
    import { kategorien } from "#lib/state/kategorien.svelte.ts";
    import { klassenText } from "#lib/utils/klassen.ts";

    interface Props {
        task: Task;
        termin: string | null;
        zurueck: string;
        schliessen?: string;
        onfreigaben: () => void;
        /** Nach dem Archivieren: neu laden. */
        onchanged: () => void;
    }

    let { task, termin, zurueck, schliessen, onfreigaben, onchanged }: Props = $props();

    // Werkzeuge nach den Rechten, die der Server mitgibt: Bearbeiten und Stellen beteiligen gehen
    // vor der Entscheidung, archivieren danach; dann zeigt der Verlauf, wer wie geantwortet hat. Bearbeitet wird im
    // Formular, mit dem der Antrag gestellt wurde, und von dort geht es hierher zurück.
    const darf = $derived(task.darf ?? []);
    const bearbeiten = $derived(
        `/antrag/${task.id}/bearbeiten?zurueck=${encodeURIComponent(page.url.pathname + page.url.search)}`,
    );

    async function archivieren(): Promise<void> {
        try {
            await taskService.archive(task.id);
            toastState.addToast(`„${task.title}“ liegt im Archiv`, "success");
        } catch (e) {
            toastState.addToast(fehlertext(e, "Archivieren hat nicht geklappt."), "error");
        }
        onchanged();
    }
</script>

<header class="border-b border-outline-variant/40 px-4 pt-3 pb-4 md:px-6">
    <div class="flex flex-wrap items-center gap-2">
        <a href={zurueck} class="btn-icon -ml-2 lg:hidden" aria-label="Zurück zur Liste" data-sveltekit-reset="false">
            <Icon name="arrow_back" groesse={24} />
        </a>
        <!-- Solange der Pfeil zurück da ist, stehen Art und Stand unter der Leiste. -->
        <div class="flex flex-wrap items-center gap-2 max-lg:order-last max-lg:w-full">
            <span class="inline-flex items-center gap-1.5 rounded-lg bg-surface-container-high px-2 py-1 text-xs font-semibold text-on-surface">
                <span class="h-2 w-2 rounded-full" style:background-color={kategorien.farbe(task.category)}></span>
                {task.category}
            </span>
            <Statusplakette status={task.status} />
        </div>
        <!-- 8 px Abstand: Symbolknöpfe zu 40 px, jeder mit 48 px Tippfläche. -->
        <div class="ml-auto flex items-center gap-2">
            {#if darf.includes("bearbeiten")}
                <a href={bearbeiten} class="btn-icon" title="Bearbeiten" aria-label="Bearbeiten">
                    <Icon name="edit" />
                </a>
            {/if}
            {#if darf.includes("beteiligen")}
                <button type="button" class="btn-icon" title="Stellen beteiligen" aria-label="Stellen beteiligen" onclick={onfreigaben}>
                    <Icon name="group" />
                </button>
            {/if}
            {#if darf.includes("archivieren") && !task.archived_at}
                <button type="button" class="btn-icon" title="Archivieren" aria-label="Archivieren" onclick={archivieren}>
                    <Icon name="archive" />
                </button>
            {/if}
            <button type="button" class="btn-icon" title="Drucken" aria-label="Drucken" onclick={() => window.print()}>
                <Icon name="print" />
            </button>
            {#if schliessen}
                <a href={schliessen} class="btn-icon max-lg:hidden" title="Schließen" aria-label="Detail schließen" data-sveltekit-reset="false">
                    <Icon name="close" />
                </a>
            {/if}
        </div>
    </div>

    <h2 id="antrag-titel" class="mt-3 text-2xl text-on-surface wrap-break-word">{task.title}</h2>

    <dl class="mt-3 grid grid-cols-1 gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
        <div class="flex items-center gap-2">
            <dt><Icon name="event" class="text-on-surface-variant" vorlesen="Termin" /></dt>
            <dd class="text-on-surface">{termin ? `${weekdayShort(termin)}, ${formatDateDE(termin)}` : "ohne Termin"}</dd>
        </div>
        <div class="flex items-center gap-2 min-w-0">
            <dt><Icon name="person" class="text-on-surface-variant" vorlesen="Lehrkraft" /></dt>
            <dd class="truncate text-on-surface">
                {task.teacher_code || "–"}
                {#if task.requestor_email}<span class="text-on-surface-variant"> · {task.requestor_email}</span>{/if}
            </dd>
        </div>
        {#if klassenText(task.class)}
            <div class="flex items-center gap-2">
                <dt><Icon name="groups" class="text-on-surface-variant" vorlesen="Klassen" /></dt>
                <dd class="text-on-surface">{klassenText(task.class)}</dd>
            </div>
        {/if}
        <div class="flex items-center gap-2">
            <dt><Icon name="inbox" class="text-on-surface-variant" vorlesen="Eingegangen" /></dt>
            <dd class="text-on-surface-variant">eingegangen {formatDate(task.created_at)}</dd>
        </div>
    </dl>
</header>
