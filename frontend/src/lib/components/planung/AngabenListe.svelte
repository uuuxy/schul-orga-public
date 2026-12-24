<!-- AngabenListe.svelte – die Angaben einer Lehrkraft zu Stunden, AGs, Aufsichten und Stundenplan und
     ihr Hinweis an die Schulleitung, in der Kurzinfo und im Dossier des Cockpits. -->
<script lang="ts">
    import type { Einsatzwuensche } from "#lib/models/api.gen.ts";
    import { angabenZeilen } from "./angaben";

    let { angaben }: { angaben: Einsatzwuensche | undefined } = $props();
    const zeilen = $derived(angabenZeilen(angaben));
</script>

{#if zeilen.length > 0}
    <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm">
        {#each zeilen as [name, wert] (name)}
            <dt class="text-on-surface-variant">{name}</dt>
            <dd class="min-w-0 whitespace-pre-line text-on-surface wrap-break-word">{wert}</dd>
        {/each}
    </dl>
{:else}
    <p class="text-sm text-on-surface-variant">Noch nichts eingetragen</p>
{/if}
