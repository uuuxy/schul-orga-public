<!-- EinsatzwuenscheAssistent.svelte – „Meine Einsatzwünsche“ in fünf Schritten (docs/ERLEDIGT.md,
     Schritt 4). Jede Angabe speichert sich selbst; der Schritt steht in der Adresse. -->
<script lang="ts">
    import { onMount } from "svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { page } from "$app/state";
    import { goto } from "$app/navigation";
    import { fehlertext } from "#lib/api/errors.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import { uiState } from "#lib/state/uiState.svelte.ts";
    import { SCHRITTE, nachbar, schrittAus, type SchrittId } from "./schritte";
    import { useEinsatzwuensche } from "./useEinsatzwuensche.svelte";
    import AssistentSchritte from "./AssistentSchritte.svelte";
    import SchrittStunden from "./SchrittStunden.svelte";
    import SchrittWeiterfuehren from "./SchrittWeiterfuehren.svelte";
    import SchrittWuensche from "./SchrittWuensche.svelte";
    import SchrittSonstiges from "./SchrittSonstiges.svelte";
    import SchrittAbsenden from "./SchrittAbsenden.svelte";

    const ew = useEinsatzwuensche();
    const schritt = $derived(schrittAus(page.url.searchParams.get("schritt")));
    const titel = $derived(SCHRITTE.find((s) => s.id === schritt)?.titel ?? "");
    const zurueck = $derived(nachbar(schritt, -1));
    const weiter = $derived(nachbar(schritt, 1));

    function gehe(ziel: SchrittId | null) {
        if (ziel) void goto(`?schritt=${ziel}`);
    }

    let fehler = $state<string | null>(null);

    async function laden(): Promise<void> {
        fehler = null;
        try {
            await ew.laden();
        } catch (e) {
            console.error("[Einsatzwünsche/laden]", e);
            fehler = fehlertext(e, "Ihre Angaben konnten nicht geladen werden.");
        }
    }

    onMount(laden);
</script>

<svelte:head>
    <title>Meine Einsatzwünsche · Schul-Orga</title>
</svelte:head>

<section class="flex min-h-screen flex-col bg-surface">
    <header class="flex items-center gap-2 px-4 pt-4 md:px-6">
        <a href="/" class="btn-icon" aria-label="Zurück zur Startseite">
            <Icon name="arrow_back" groesse={24} />
        </a>
        <h1 class="text-2xl text-on-surface">Meine Einsatzwünsche {uiState.schoolYear}</h1>
    </header>

    <AssistentSchritte aktuell={schritt} />

    {#if ew.geladen && ew.readOnly}
        <p role="status" class="mx-4 mt-3 rounded-xl bg-secondary-container px-4 py-3 text-sm text-on-secondary-container md:mx-6">
            {ew.frist
                ? "Die Abfrage ist beendet. Ihre Angaben bleiben gespeichert, ändern können Sie sie nicht mehr."
                : "Die Abfrage hat noch nicht begonnen. Sobald die Schulleitung sie startet, können Sie hier alles eintragen."}
        </p>
    {/if}

    <main class="flex-1 px-4 py-6 md:px-6">
        <h2 class="mb-4 text-xl text-on-surface">{titel}</h2>
        {#if fehler || !ew.geladen}
            <Ladezustand laedt={!fehler} {fehler} onerneut={laden} />
        {:else if schritt === "stunden"}
            <SchrittStunden {ew} />
        {:else if schritt === "weiterfuehren"}
            <SchrittWeiterfuehren {ew} />
        {:else if schritt === "wuensche"}
            <SchrittWuensche {ew} />
        {:else if schritt === "sonstiges"}
            <SchrittSonstiges {ew} />
        {:else}
            <SchrittAbsenden {ew} />
        {/if}
    </main>

    <footer class="sticky bottom-0 z-30 flex items-center justify-between gap-3 border-t border-outline-variant bg-surface px-4 py-3 md:px-6">
        <Button variant="text" disabled={!zurueck} onclick={() => gehe(zurueck)}>Zurück</Button>
        {#if weiter}
            <Button onclick={() => gehe(weiter)}>Weiter</Button>
        {/if}
    </footer>
</section>
