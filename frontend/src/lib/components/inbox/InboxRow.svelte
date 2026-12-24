<!-- InboxRow.svelte – Eine Zeile im Eingang (M3 List Item, dreizeilig).
     Vorn ein Kalenderblatt mit dem Termin, dann Titel, Typ · Kürzel · Klasse und
     – nur wenn es etwas zu sagen gibt – ein Hinweis (Einwand, neuer Kommentar, wartet auf …).
     Ein Link statt eines Knopfs: Die Auswahl steht in der Adresse (?antrag=…),
     so funktionieren Zurück, Neuladen und „in neuem Tab öffnen". -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { Task } from "#lib/models/task.ts";
    import { calculateUrgency, getUrgencyTag, URGENCY_CLASSES } from "#lib/utils/urgency.ts";
    import { formatDateDE, getTaskDateISO, weekdayShort } from "#lib/utils/taskDate.ts";
    import { kategorien } from "#lib/state/kategorien.svelte.ts";
    import { klassenText } from "#lib/utils/klassen.ts";
    import { neuerKommentar, nichtErreicht, objections, sinceLabel, waitingFor } from "./inboxLogic";

    interface Props {
        task: Task;
        selected: boolean;
        /** „In Abstimmung" zeigt, wer noch fehlt; einen Einwand zeigen beide. */
        art: "entscheidung" | "abstimmung";
    }

    let { task, selected, art }: Props = $props();

    const iso = $derived(getTaskDateISO(task));
    const dringlichkeit = $derived(calculateUrgency(task));
    // Nur heute/morgen/in 2–3 Tagen bekommt eine Marke; „verstrichen" sagt
    // schon die Gruppenüberschrift.
    const marke = $derived(
        dringlichkeit.level === "critical" || dringlichkeit.level === "warning" ? getUrgencyTag(task) : "",
    );
    // Ein Einwand ist wichtiger als die Frage, auf wen noch gewartet wird.
    const einwaende = $derived(objections(task));
    const wartet = $derived(art === "abstimmung" ? waitingFor(task) : null);
    const unerreicht = $derived(nichtErreicht(task));
    const kommentar = $derived(neuerKommentar(task));
    const klassen = $derived(klassenText(task.class));
</script>

<a
    href="?antrag={task.id}"
    class="m3-state flex items-start gap-3 rounded-2xl px-3 py-2.5 no-underline
        {selected ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface'}"
    aria-current={selected ? "true" : undefined}
    data-sveltekit-reset="false"
>
    <div
        class="flex w-12 shrink-0 flex-col items-center rounded-xl py-1
            {dringlichkeit.level === 'past' ? 'bg-surface-container-highest text-on-surface-variant' : 'bg-surface-container-high text-on-surface'}"
        aria-hidden={iso ? undefined : "true"}
    >
        {#if iso}
            <span class="text-xs">{weekdayShort(iso)}</span>
            <span class="text-sm font-semibold">{formatDateDE(iso, false)}</span>
        {:else}
            <Icon name="event_busy" class="my-1" />
        {/if}
    </div>

    <div class="min-w-0 flex-1">
        <div class="flex items-start gap-2">
            <span class="min-w-0 flex-1 truncate text-base font-semibold">{task.title}</span>
            {#if marke}
                <span class="shrink-0 rounded-full px-2 py-0.5 text-xs font-semibold {URGENCY_CLASSES[dringlichkeit.level]}"
                    >{marke}</span
                >
            {/if}
        </div>
        <div class="flex min-w-0 items-center gap-1.5 text-sm {selected ? '' : 'text-on-surface-variant'}">
            <span class="h-2 w-2 shrink-0 rounded-full" style:background-color={kategorien.farbe(task.category)}></span>
            <span class="truncate">
                {task.category}{#if task.teacher_code}&nbsp;· {task.teacher_code}{/if}{#if klassen}&nbsp;· {klassen}{/if}
            </span>
            {#if task.attachments?.length}
                <Icon name="attach_file" groesse={18} vorlesen="mit Anhang" />
            {/if}
        </div>
        {#if einwaende.length}
            <p class="mt-1 flex items-center gap-1 text-xs font-semibold text-error">
                <Icon name="report" groesse={18} />
                Einwand: {einwaende.join(", ")}
            </p>
        {/if}
        {#if unerreicht.length}
            <p class="mt-1 flex items-center gap-1 text-xs font-semibold text-error">
                <Icon name="report" groesse={18} />
                E-Mail kam nicht an: {unerreicht.map((b) => b.role).join(", ")}
            </p>
        {/if}
        {#if kommentar}
            <p class="mt-1 flex items-center gap-1 text-xs font-semibold {selected ? '' : 'text-primary'}">
                <Icon name="comment" groesse={18} />
                Neuer Kommentar: {kommentar}
            </p>
        {:else if !einwaende.length && !unerreicht.length && wartet && wartet.stellen.length}
            <p class="mt-1 flex items-center gap-1 text-xs {selected ? '' : 'text-on-surface-variant'}">
                <Icon name="hourglass_top" groesse={18} />
                Wartet auf {wartet.stellen.join(", ")}{#if wartet.seitTagen !== null}&nbsp;{sinceLabel(wartet.seitTagen)}{/if}
            </p>
        {/if}
    </div>
</a>
