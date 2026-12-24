<!-- Terminmarke.svelte – Wochentag und Datum eines Antrags als Marke vor dem Titel, in den Karten
     der Beteiligten und in den Terminlisten. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import { formatDateDE, weekdayShort } from "#lib/utils/taskDate.ts";

    interface Props {
        /** „2026-12-31“, ohne Termin leer. */
        termin: string | null;
    }

    let { termin }: Props = $props();
</script>

<span class="flex w-12 shrink-0 flex-col items-center rounded-xl bg-surface-container-high py-1 text-on-surface">
    {#if termin}
        <span class="text-xs">{weekdayShort(termin)}</span>
        <span class="text-sm font-semibold">{formatDateDE(termin, false)}</span>
    {:else}
        <Icon name="event_busy" class="my-1" vorlesen="ohne Termin" />
    {/if}
</span>
