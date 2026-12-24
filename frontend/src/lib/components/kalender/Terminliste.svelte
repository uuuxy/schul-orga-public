<!-- Terminliste.svelte – Termine nach Monaten, wie die Terminübersicht im Google Kalender: vorn das
     Datum, dahinter eine Sanduhr, solange nicht entschieden ist. Für die Schulleitung führt jede
     Zeile zum Antrag. -->
<script lang="ts">
    import type { Termin } from "#lib/api/termine.ts";
    import Terminmarke from "#lib/components/task/Terminmarke.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import { antragsLink, istOffen, nachMonat, terminTag, terminText } from "./terminliste";

    interface Props {
        termine: Termin[];
        verlinkt?: boolean;
        /** Steht der Monat schon darüber, nennt ihn die Liste nur dem Screenreader. */
        titelVersteckt?: boolean;
    }

    let { termine, verlinkt = false, titelVersteckt = false }: Props = $props();
</script>

<div class="flex flex-col gap-6">
    {#each nachMonat(termine) as gruppe (gruppe.monat)}
        <Liste titel={gruppe.monat} anzahl={gruppe.termine.length} {titelVersteckt}>
            {#each gruppe.termine as termin (termin.id)}
                <ListenZeile titel={termin.title} text={terminText(termin)} href={verlinkt ? antragsLink(termin) : undefined}>
                    {#snippet vorne()}<Terminmarke termin={terminTag(termin)} />{/snippet}
                    {#snippet hinten()}{#if istOffen(termin)}<Icon name="hourglass_top" class="text-on-surface-variant" />{/if}{/snippet}
                </ListenZeile>
            {/each}
        </Liste>
    {/each}
</div>
