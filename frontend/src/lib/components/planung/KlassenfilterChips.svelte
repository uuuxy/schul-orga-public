<!-- KlassenfilterChips.svelte – Zweig und Jahrgang der Matrix, im Cockpit und im Assistenten. -->
<script lang="ts">
    import FilterAuswahl from "#lib/components/ui/FilterAuswahl.svelte";
    import { ALLE, type Klassenfilter } from "./klassenfilter.svelte";
    import { branchDisplayNames, jahrgangName } from "./zweige";

    let { filter }: { filter: Klassenfilter } = $props();

    const zweige = [{ value: ALLE, label: "Alle Zweige" }, ...Object.values(branchDisplayNames).map((name) => ({ value: name, label: name }))];
    const jahrgaenge = $derived([{ value: ALLE, label: "Alle Jahrgänge" }, ...filter.jahrgaenge.map((j) => ({ value: String(j), label: jahrgangName(Number(j)) }))]);
</script>

<FilterAuswahl label="Zweig" bind:value={filter.zweig} optionen={zweige} alle={ALLE} />
<FilterAuswahl label="Jahrgang" bind:value={filter.jahrgang} optionen={jahrgaenge} alle={ALLE} />
