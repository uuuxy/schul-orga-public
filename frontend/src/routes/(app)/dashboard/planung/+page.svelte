<!-- /dashboard/planung – die Jahresplanung: der Ablauf in vier Schritten, darin das Cockpit und die
     Klassen als eigene Ansichten. Nur für Administratoren (Root-Layout). -->
<script lang="ts">
    import WishMatrix from "#lib/components/planung/WishMatrix.svelte";
    import PlanungAblauf from "#lib/components/planung/ablauf/PlanungAblauf.svelte";
    import KlassenAnsicht from "#lib/components/planung/ablauf/KlassenAnsicht.svelte";
    import { planungsAdresse } from "#lib/components/planung/ablauf/adresse.ts";
    import { uiState } from "#lib/state/uiState.svelte.ts";

    let { data } = $props();
</script>

<!-- Die anderen Ansichten setzen ihren Titel selbst (PageHeader). -->
<svelte:head>
    {#if data.ansicht === "cockpit"}<title>Planung · Schul-Orga</title>{/if}
</svelte:head>

{#if data.ansicht === "cockpit"}
    <div class="flex flex-1 flex-col overflow-hidden">
        <WishMatrix ansicht="cockpit" zurueck={planungsAdresse(uiState.schoolYear)} />
    </div>
{:else if data.ansicht === "klassen"}
    <KlassenAnsicht />
{:else}
    <PlanungAblauf />
{/if}
