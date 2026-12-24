<!-- Stufenbilanz.svelte – Stunden der eigenen Wünsche je Stufe gegen das Soll. Ein Hinweis, keine Grenze. -->
<script lang="ts">
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { PRIORITAETEN, prioritaetKlasse } from "../prioritaet";
    import { stundenText } from "../stundenText";
    import { bilanzHinweis, stundenJeStufe } from "./schritte";
    import type { Einsatzwuensche } from "./useEinsatzwuensche.svelte";

    let { ew }: { ew: Einsatzwuensche } = $props();
    const summe = $derived(stundenJeStufe(matrixState.wuensche, authState.kuerzel, matrixState.stundenIn));
    const hinweis = $derived(bilanzHinweis(ew.soll, summe[0]));
</script>

<div class="flex flex-wrap items-center gap-x-6 gap-y-2 rounded-xl bg-surface-container px-4 py-3 text-sm" aria-live="polite">
    {#each PRIORITAETEN as p, i (p.stufe)}
        <span class="inline-flex items-center gap-2 text-on-surface">
            <span class="flex h-5 w-5 items-center justify-center rounded-full text-label-small font-bold {prioritaetKlasse(p.stufe)}">{p.stufe}</span>
            {p.wort}: <strong>{stundenText(summe[i])} Std.</strong>
        </span>
    {/each}
    <span class="text-on-surface-variant">Ihr Soll: <strong class="text-on-surface">{stundenText(ew.soll)} Std.</strong></span>
</div>
{#if hinweis}
    <p class="mt-2 max-w-prose text-sm text-on-surface-variant">{hinweis}</p>
{/if}
