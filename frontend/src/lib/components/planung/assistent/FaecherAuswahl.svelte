<!-- FaecherAuswahl.svelte – Die eigenen Fächer als M3-Eingabe-Chips, dazu eine Auswahl zum Hinzufügen. -->
<script lang="ts">
    import FilterAuswahl from "#lib/components/ui/FilterAuswahl.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";

    let { disabled = false }: { disabled?: boolean } = $props();

    const verfuegbar = $derived(
        matrixState.subjects
            .filter((s) => !s.is_special_role && !matrixState.meineFaecher.some((m) => m.id === s.id))
            .sort((a, b) => a.name.localeCompare(b.name, "de"))
    );
    const optionen = $derived([{ value: "", label: "Fach hinzufügen" }, ...verfuegbar.map((s) => ({ value: s.id, label: `${s.name} (${s.id})` }))]);

    function hinzufuegen(id: string): void {
        const fach = verfuegbar.find((s) => s.id === id);
        if (fach) matrixState.setzeMeineFaecher([...matrixState.meineFaecher, fach]);
    }
</script>

<div class="flex flex-wrap items-center gap-x-4 gap-y-4">
    {#each matrixState.meineFaecher as fach (fach.id)}
        <span class="inline-flex h-8 items-center rounded-lg border border-outline-variant pl-3 text-sm font-medium text-on-surface-variant {disabled ? 'pr-3' : ''}">
            {fach.name}
            {#if !disabled}
                <button type="button" class="tippflaeche mx-1 flex h-6 w-6 items-center justify-center rounded-full hover:bg-surface-container-highest" aria-label="{fach.name} entfernen" onclick={() => matrixState.setzeMeineFaecher(matrixState.meineFaecher.filter((f) => f.id !== fach.id))}>
                    <Icon name="close" groesse={18} />
                </button>
            {/if}
        </span>
    {:else}
        <span class="text-sm text-on-surface-variant">Noch keine Fächer.</span>
    {/each}
    {#if !disabled}
        <FilterAuswahl label="Fach hinzufügen" bind:value={() => "", hinzufuegen} {optionen} />
    {/if}
</div>
