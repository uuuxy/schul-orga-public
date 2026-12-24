<!-- MatrixToolbar.svelte – die Filter des Cockpits: Schuljahr, Zweig, Jahrgang, Fach. Auf schmalen
     Bildschirmen eine Zeile zum Wischen, wie M3 es für Chips vorsieht. -->
<script lang="ts">
    import { goto } from "$app/navigation";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { uiState } from "#lib/state/uiState.svelte.ts";
    import FilterAuswahl from "#lib/components/ui/FilterAuswahl.svelte";
    import KlassenfilterChips from "./KlassenfilterChips.svelte";
    import { planungsAdresse } from "./ablauf/adresse";
    import type { createMatrixLogic } from "./wishMatrixLogic.svelte";

    let { logic }: { logic: ReturnType<typeof createMatrixLogic> } = $props();

    const jahre = $derived(uiState.getAvailableSchoolYears().map((jahr) => ({ value: jahr, label: `Schuljahr ${jahr}` })));
    const faecher = $derived([
        { value: "Alle", label: "Alle Fächer" },
        ...matrixState.subjects.filter((s) => !s.is_special_role).map((s) => ({ value: s.id, label: s.name })),
    ]);
</script>

<div role="group" aria-label="Filter" class="mb-2 flex shrink-0 items-center gap-x-2 gap-y-4 overflow-x-auto py-2 md:flex-wrap">
    <FilterAuswahl label="Schuljahr" optionen={jahre}
        bind:value={() => uiState.schoolYear, (jahr) => goto(planungsAdresse(jahr, "cockpit"), { replace: true, reset: false })} />
    <KlassenfilterChips filter={logic.klassenfilter} />
    <FilterAuswahl label="Fach" bind:value={logic.filterFach} optionen={faecher} alle="Alle" />
</div>
