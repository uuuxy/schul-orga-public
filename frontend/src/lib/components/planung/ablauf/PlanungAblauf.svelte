<!-- PlanungAblauf.svelte – die Planungsseite der Schulleitung: der Jahresablauf in vier Schritten,
     jeder mit seinem Stand und seinen Knöpfen (docs/ERLEDIGT.md, Schritt 5). -->
<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { neuLadenBei } from "#lib/api/live.svelte.ts";
    import { planung } from "#lib/api/planung.ts";
    import PageHeader from "#lib/components/shell/PageHeader.svelte";
    import SegmentedToggle from "#lib/components/common/SegmentedToggle.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import { uiState } from "#lib/state/uiState.svelte.ts";
    import { planungsAdresse } from "./adresse";
    import { cockpitStand } from "./ablaufTexte";
    import AblaufZeile from "./AblaufZeile.svelte";
    import SchrittVorbereiten from "./SchrittVorbereiten.svelte";
    import SchrittSammeln from "./SchrittSammeln.svelte";
    import SchrittAbschliessen from "./SchrittAbschliessen.svelte";
    import { useJahresstand } from "./useJahresstand.svelte";

    const ablauf = useJahresstand(planung.ablauf);
    onMount(() => neuLadenBei(["planungsstand", "klassen"], ablauf.laden));
    const jahre = uiState.getAvailableSchoolYears().map((jahr) => ({ value: jahr, label: jahr }));

    function waehleJahr(jahr: string) {
        void goto(planungsAdresse(jahr), { replace: true, reset: false });
    }
</script>

<PageHeader title="Planung" subtitle="Der Jahresablauf in vier Schritten">
    {#snippet actions()}
        <div role="group" aria-label="Schuljahr">
            <SegmentedToggle options={jahre} value={uiState.schoolYear} onchange={waehleJahr} />
        </div>
    {/snippet}
</PageHeader>

<div class="min-h-0 flex-1 overflow-y-auto px-4 py-6 md:px-6">
    {#if ablauf.stand}
        {const stand = $derived(ablauf.stand)}
        {const cockpit = $derived(cockpitStand(stand))}
        <div class="flex max-w-3xl flex-col gap-10">
            <SchrittVorbereiten {ablauf} {stand} />
            <SchrittSammeln {ablauf} {stand} />
            <Liste titel="3. Verteilen" hinweis="Wer welche Klasse in welchem Fach bekommt.">
                <AblaufZeile titel="Cockpit" zustand={cockpit.zustand} text={cockpit.text}>
                    {#if stand.klassen > 0}
                        <a href={planungsAdresse(stand.school_year, "cockpit")} class="btn-tonal shrink-0 text-sm no-underline" aria-label="Cockpit öffnen">Öffnen</a>
                    {/if}
                </AblaufZeile>
            </Liste>
            <SchrittAbschliessen {ablauf} {stand} />
        </div>
    {:else}
        <Ladezustand laedt={!ablauf.fehler} fehler={ablauf.fehler} onerneut={ablauf.laden} />
    {/if}
</div>
