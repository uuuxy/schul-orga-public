<!-- / – einen Antrag stellen: erst die Art wählen, dann ihr Formular (/?art=Tagesexkursion). -->
<script lang="ts">
    import { page } from "$app/state";
    import DigitalerAntrag from "#lib/components/DigitalerAntrag.svelte";
    import Antragsarten from "#lib/components/form/Antragsarten.svelte";
    import KlassenfahrtHinweis from "#lib/components/form/KlassenfahrtHinweis.svelte";
    import MeineSeite, { type Zurueck } from "#lib/components/shell/MeineSeite.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import { KLASSENFAHRT } from "#lib/constants/categories.ts";
    import { kategorien } from "#lib/state/kategorien.svelte.ts";

    const arten = $derived.by(() => {
        const namen = kategorien.liste.map((k) => k.name);
        return namen.length ? [...new Set([...namen, KLASSENFAHRT])].sort((a, b) => a.localeCompare(b, "de")) : [];
    });
    const art = $derived(arten.find((a) => a === page.url.searchParams.get("art")));
    const zurueck: Zurueck = { href: "/", label: "Andere Antragsart", icon: "arrow_back" };

    // Zur Wahl steht, was es jetzt gibt, auch wenn das Fenster seit Tagen offen ist. Ein angefangenes
    // Formular bleibt dagegen, wie es ist.
    $effect(() => {
        if (!art) void kategorien.neuLaden();
    });
</script>

{#if art === KLASSENFAHRT}
    <MeineSeite titel={art} {zurueck}><KlassenfahrtHinweis /></MeineSeite>
{:else if art}
    {#key art}<DigitalerAntrag {art} {zurueck} />{/key}
{:else}
    <MeineSeite titel="Neuer Antrag" untertitel="Worum geht es?">
        {#if arten.length}
            <Antragsarten {arten} />
        {:else}
            <Ladezustand laedt={!kategorien.fehler} fehler="Die Antragsarten konnten nicht geladen werden." onerneut={() => kategorien.neuLaden()} />
        {/if}
    </MeineSeite>
{/if}
