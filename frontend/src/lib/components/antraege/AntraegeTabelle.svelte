<!-- AntraegeTabelle.svelte – Die Antragsliste als M3-Datentabelle (Reiter „Alle").
     Eine Zeile pro Antrag, Spalten zum Vergleichen. Ein Klick auf die Zeile
     öffnet rechts dieselbe Detailansicht wie im Eingang; entschieden, bearbeitet
     und gedruckt wird nur dort (docs/ERLEDIGT.md, Schritt 2). Gleiche Bausteine
     wie im Eingang (Typ-Punkt, Einwand-Hinweis, Status-Plakette).
     Wie viele Spalten es gibt, hängt am Platz, nicht am Fenster: Neben dem offenen
     Detail und am Handy stehen Lehrkraft, Klasse und Termin unter dem Titel. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { Task } from "#lib/models/task.ts";
    import { TaskStatus, istOffen } from "#lib/types/domain.ts";
    import { calculateUrgency, getUrgencyTag, URGENCY_CLASSES } from "#lib/utils/urgency.ts";
    import { formatDateDE, getTaskDateISO, weekdayShort } from "#lib/utils/taskDate.ts";
    import { formatDate } from "#lib/utils/date.ts";
    import { objections } from "#lib/components/inbox/inboxLogic.ts";
    import { kategorien } from "#lib/state/kategorien.svelte.ts";
    import { klassenText } from "#lib/utils/klassen.ts";
    import Statusplakette from "#lib/components/task/Statusplakette.svelte";

    interface Props {
        tasks: Task[];
        /** Mit Auswahl-Spalte für Sammelaktionen; im Archiv gibt es keine. */
        auswahl: boolean;
        selection: Set<number>;
        /** Der Antrag, dessen Detail gerade rechts offen ist. */
        selectedId: number | null;
        onopen: (task: Task) => void;
        ontoggleSelection: (id: number) => void;
        ontoggleAll: (ids: number[], alleGewaehlt: boolean) => void;
    }

    let { tasks, auswahl, selection, selectedId, onopen, ontoggleSelection, ontoggleAll }: Props = $props();

    const alleGewaehlt = $derived(tasks.length > 0 && tasks.every((t) => selection.has(t.id)));
    const teilsGewaehlt = $derived(!alleGewaehlt && tasks.some((t) => selection.has(t.id)));
</script>

<!-- Häkchen in einer Zelle von 48 × 48 px: Die Beschriftung um das Kästchen ist die Tippfläche.
     Die Zelle rückt 12 px ein, sonst schnitte die Rundung der Tabelle die Ecke der Fläche ab. -->
{#snippet auswahlfeld(label: string, checked: boolean, onchange: () => void, indeterminate = false)}
    <label class="flex h-12 w-12 cursor-pointer items-center justify-center">
        <input type="checkbox" class="h-4.5 w-4.5 accent-primary" {checked} {indeterminate} {onchange} aria-label={label} />
    </label>
{/snippet}

{#snippet marke(task: Task)}
    {const { level } = $derived(calculateUrgency(task))}
    {#if level === "critical" || level === "warning"}
        <span class="ml-1 rounded-full px-2 py-0.5 text-xs font-semibold {URGENCY_CLASSES[level]}">{getUrgencyTag(task)}</span>
    {/if}
{/snippet}

<div class="@container overflow-hidden rounded-2xl border border-outline-variant/60 bg-surface-container-lowest">
    <table class="w-full text-sm text-on-surface">
        <thead class="bg-surface-container-low text-left text-xs text-on-surface-variant">
            <tr>
                {#if auswahl}
                    <th class="w-15 py-0 pr-0 pl-3">
                        {@render auswahlfeld("Alle sichtbaren Anträge auswählen", alleGewaehlt, () => ontoggleAll(tasks.map((t) => t.id), alleGewaehlt), teilsGewaehlt)}
                    </th>
                {/if}
                <th class="hidden px-3 py-3 font-semibold @3xl:table-cell">Termin</th>
                <th class="px-3 py-3 font-semibold">Antrag</th>
                <th class="hidden px-3 py-3 font-semibold @3xl:table-cell">Lehrkraft</th>
                <th class="hidden px-3 py-3 font-semibold @3xl:table-cell">Klasse</th>
                <th class="hidden px-3 py-3 font-semibold @xl:table-cell">Status</th>
                <th class="hidden px-3 py-3 font-semibold @5xl:table-cell">Eingang</th>
            </tr>
        </thead>
        <tbody class="divide-y divide-outline-variant/40">
            {#each tasks as task (task.id)}
                {const iso = $derived(getTaskDateISO(task))}
                {const einwaende = $derived(objections(task))}
                {const klassen = $derived(klassenText(task.class))}
                {const gewaehlt = $derived(selection.has(task.id))}
                {const offenImDetail = $derived(task.id === selectedId)}
                <!-- Die ganze Zeile ist Klickfläche; für Tastatur und Screenreader ist es der Titel-Knopf. -->
                <tr
                    class="cursor-pointer align-top transition-colors
                        {offenImDetail ? 'bg-secondary-container' : gewaehlt ? 'bg-secondary-container/50' : 'hover:bg-surface-container-low'}"
                    onclick={() => onopen(task)}
                >
                    {#if auswahl}
                        <!-- Die Auswahl für Sammelaktionen öffnet kein Detail. -->
                        <td class="py-0 pr-0 pl-3" onclick={(e) => e.stopPropagation()}>
                            {@render auswahlfeld(`Auswählen: ${task.title}`, gewaehlt, () => ontoggleSelection(task.id))}
                        </td>
                    {/if}
                    <td class="hidden whitespace-nowrap px-3 py-3 @3xl:table-cell">
                        {#if iso}
                            <span class="font-semibold">{weekdayShort(iso)}, {formatDateDE(iso)}</span>
                            {@render marke(task)}
                        {:else}
                            <span class="text-on-surface-variant">ohne Termin</span>
                        {/if}
                    </td>
                    <td class="px-3 py-3 @3xl:min-w-56">
                        <button
                            type="button"
                            class="tippflaeche text-left font-semibold wrap-break-word hover:underline focus-visible:underline"
                            aria-current={offenImDetail ? "true" : undefined}
                            onclick={(e) => {
                                e.stopPropagation();
                                onopen(task);
                            }}>{task.title}</button
                        >
                        <!-- Fließtext, damit die Zeile hinter einem Punkt umbricht und nicht davor. -->
                        <p class="text-xs text-on-surface-variant">
                            <span class="mr-1 inline-block h-2 w-2 rounded-full" style:background-color={kategorien.farbe(task.category)}></span>
                            {task.category}<span class="@3xl:hidden"
                                >{#each [task.teacher_code, klassen, iso && `${weekdayShort(iso)}, ${formatDateDE(iso, false)}`].filter(Boolean) as teil (teil)}&nbsp;· {teil}{/each}{@render marke(task)}</span
                            >
                            {#if task.attachments?.length}
                                <Icon name="attach_file" groesse={18} class="align-middle" vorlesen="mit Anhang" />
                            {/if}
                        </p>
                        <div class="mt-1 @xl:hidden"><Statusplakette status={task.status} /></div>
                        {#if einwaende.length && istOffen(task)}
                            <p class="mt-1 flex items-center gap-1 text-xs font-semibold text-error">
                                <Icon name="report" groesse={18} />
                                Einwand: {einwaende.join(", ")}
                            </p>
                        {:else if task.status === TaskStatus.Rejected && task.rejection_reason}
                            <p class="mt-1 text-xs text-error">Grund: {task.rejection_reason}</p>
                        {/if}
                    </td>
                    <td class="hidden whitespace-nowrap px-3 py-3 @3xl:table-cell">{task.teacher_code || "–"}</td>
                    <td class="hidden px-3 py-3 @3xl:table-cell">{klassen || "–"}</td>
                    <td class="hidden px-3 py-3 @xl:table-cell"><Statusplakette status={task.status} /></td>
                    <td class="hidden whitespace-nowrap px-3 py-3 text-xs text-on-surface-variant @5xl:table-cell">
                        {formatDate(task.created_at, false)}
                    </td>
                </tr>
            {/each}
        </tbody>
    </table>
</div>
