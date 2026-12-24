<script lang="ts">
    /**
     * /antrag/{id}/bearbeiten – einen Antrag über das Formular ändern, mit dem er gestellt wurde
     * (Schritt 8): die Lehrkraft ihren eigenen, die Schulleitung jeden, beide vor der
     * Entscheidung. Wie in Google Kalender eine eigene Seite mit „Schließen“ statt eines Dialogs.
     * Nach dem Speichern geht es zurück, woher man kam (?zurueck=, nur Pfade dieser App).
     */
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { antragAendern } from "#lib/api/antragAendern.ts";
    import { fehlertext } from "#lib/api/errors.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import DigitalerAntrag from "#lib/components/DigitalerAntrag.svelte";
    import MeineSeite, { type Zurueck } from "#lib/components/shell/MeineSeite.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import type { AntragFormular } from "#lib/models/task.ts";
    import { eigenerPfad } from "#lib/utils/eigenerPfad.ts";

    const zurueck = $derived<Zurueck>({ href: eigenerPfad(page.url.searchParams.get("zurueck"), "/meine-antraege"), label: "Schließen", icon: "close" });
    let antrag = $state<AntragFormular | null>(null);
    let fehler = $state<string | null>(null);

    onMount(async () => {
        try {
            antrag = await antragAendern.laden(Number(page.params.id));
        } catch (e) {
            // Schon entschieden, nicht der eigene oder keine Verbindung: Der Server sagt es.
            fehler = fehlertext(e, "Der Antrag konnte nicht geladen werden.");
        }
    });

    function gespeichert(): void {
        toastState.addToast("Änderungen gespeichert", "success");
        void goto(zurueck.href);
    }
</script>

{#if antrag}
    <DigitalerAntrag art={antrag.category} vorlage={antrag} {zurueck} ongespeichert={gespeichert} />
{:else}
    <MeineSeite titel="Antrag bearbeiten" {zurueck}>
        {#if fehler}
            <div class="rounded-2xl bg-surface-container-lowest">
                <Leerzustand icon="edit_off" titel="Bearbeiten geht nicht" hinweis={fehler}>
                    <a href={zurueck.href} class="btn-text no-underline">Zurück</a>
                </Leerzustand>
            </div>
        {:else}
            <Ladezustand laedt fehler={null} onerneut={() => undefined} />
        {/if}
    </MeineSeite>
{/if}
