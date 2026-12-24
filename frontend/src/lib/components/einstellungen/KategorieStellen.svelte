<!-- KategorieStellen.svelte – Welche Stellen ein Antrag dieser Kategorie von Anfang an braucht
     (Regeln je Kategorie, docs/ERLEDIGT.md Schritt 8). Wer ihn nur zur Kenntnis bekommt, steht dabei. -->
<script lang="ts">
    import M3FilterChip from "#lib/components/ui/M3FilterChip.svelte";
    import type { Department } from "#lib/models/api.gen.ts";

    interface Props {
        /** Die Stellen zur Auswahl (Abteilungen der Art „stelle“). */
        stellen: Department[];
        /** Die gewählten Stellen (Department.id). */
        gewaehlt?: string[];
    }

    let { stellen, gewaehlt = $bindable([]) }: Props = $props();

    function umschalten(id: string): void {
        gewaehlt = gewaehlt.includes(id) ? gewaehlt.filter((g) => g !== id) : [...gewaehlt, id];
    }
</script>

{#if stellen.length}
    <fieldset class="flex flex-col gap-2">
        <legend class="mb-2 text-sm font-medium text-on-surface">Von Anfang an beteiligt</legend>
        <div class="flex flex-wrap gap-x-2 gap-y-4">
            {#each stellen as stelle (stelle.id)}
                <M3FilterChip
                    label={stelle.zur_kenntnis ? `${stelle.name} (zur Kenntnis)` : stelle.name}
                    selected={gewaehlt.includes(stelle.id)}
                    onclick={() => umschalten(stelle.id)}
                />
            {/each}
        </div>
        <p class="text-xs text-on-surface-variant">
            Diese Stellen werden beim Einreichen angefragt, die Zweigleitung nach der Klasse. Weitere
            ergänzt die Schulleitung im Antrag.
        </p>
    </fieldset>
{/if}
