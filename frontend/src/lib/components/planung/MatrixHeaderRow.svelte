<!-- MatrixHeaderRow.svelte – die Kopfzeile der Matrix: je Klasse der Name und, für die
     Schulleitung, wie viele Stunden dort noch offen sind. In der Ecke die Summe. -->
<script lang="ts">
    import type { Class } from "#lib/models/api.gen.ts";
    import { deviceState } from "#lib/state/deviceState.svelte.ts";
    import { offenText, type Summe } from "./offeneStunden";

    interface Props {
        klassen: Class[];
        /** Offene Stunden je Klasse; null, wo sie niemand sehen soll (Lehrkräfte). */
        jeKlasse: Record<string, Summe> | null;
        gesamt: Summe | undefined;
    }

    let { klassen, jeKlasse, gesamt }: Props = $props();
</script>

{#snippet offen(summe: Summe | undefined)}
    <span class="mt-0.5 block whitespace-nowrap text-label-small font-normal text-on-surface-variant">{offenText(summe)}</span>
{/snippet}

<thead class="sticky top-0 z-20 bg-surface">
    <tr>
        <th scope="col" class="sticky left-0 top-0 z-20 w-36 border-b border-r border-outline-variant bg-surface py-3 pl-0 pr-3 text-left text-label-small font-medium text-on-surface-variant">
            Fach / Klasse
            {#if jeKlasse}{@render offen(gesamt)}{/if}
        </th>
        {#each klassen as klasse (klasse.id)}
            <th scope="col" class="border-b border-outline-variant text-center text-sm font-medium text-on-surface {deviceState.isTouch ? 'min-w-[140px] px-4 py-4' : 'min-w-[120px] px-3 py-3'} {deviceState.isUltraWide ? 'max-w-[220px]' : ''}">
                {klasse.name}
                {#if jeKlasse}{@render offen(jeKlasse[klasse.id])}{/if}
            </th>
        {/each}
    </tr>
</thead>
