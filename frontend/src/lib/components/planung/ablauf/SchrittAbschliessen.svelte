<!-- SchrittAbschliessen.svelte – Schritt 4 der Planungsseite: veröffentlichen (und zurücknehmen),
     Export für Untis, Klassen ins nächste Schuljahr fortschreiben. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import type { Ablauf } from "#lib/models/api.gen.ts";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import { anzahl, fortschreibenStand, veroeffentlichungStand } from "./ablaufTexte";
    import AblaufZeile from "./AblaufZeile.svelte";
    import FortschreibenDialog from "./FortschreibenDialog.svelte";
    import type { Steuerung } from "./useJahresstand.svelte";
    import VeroeffentlichenDialog from "./VeroeffentlichenDialog.svelte";

    let { ablauf, stand }: { ablauf: Steuerung; stand: Ablauf } = $props();

    let dialog = $state<"veroeffentlichen" | "fortschreiben" | null>(null);
    const veroeffentlichung = $derived(veroeffentlichungStand(stand));
    const naechstes = $derived(fortschreibenStand(stand));

    async function zuruecknehmen() {
        const jahr = stand.school_year;
        const ja = await bestaetigen({
            titel: "Veröffentlichung zurücknehmen?",
            text: "Lehrkräfte sehen ihre Zuteilungen dann nicht mehr. Die Abfrage der Einsatzwünsche bleibt beendet.",
            bestaetigen: "Zurücknehmen"
        });
        if (ja) await ablauf.ausfuehren(() => planung.nimmZurueck(jahr), () => "Veröffentlichung zurückgenommen.");
    }
</script>

<Liste titel="4. Abschließen" hinweis="Das Ergebnis zeigen und weitergeben.">
    <AblaufZeile titel="Veröffentlichen" zustand={veroeffentlichung.zustand} text={veroeffentlichung.text}>
        {#if stand.veroeffentlicht_am}
            <Button variant="text" class="shrink-0 text-sm" aria-label="Veröffentlichung zurücknehmen" disabled={ablauf.arbeitet} onclick={zuruecknehmen}>Zurücknehmen</Button>
        {:else}
            <Button variant="text" class="shrink-0 text-sm" aria-label="Planung veröffentlichen" disabled={ablauf.arbeitet || stand.zuteilungen === 0} onclick={() => (dialog = "veroeffentlichen")}>Veröffentlichen</Button>
        {/if}
    </AblaufZeile>
    <AblaufZeile titel="Untis-Export" icon="table_chart" text={stand.zuteilungen ? `${anzahl(stand.zuteilungen, "Zuteilung", "Zuteilungen")} als CSV` : "Noch keine Zuteilungen"}>
        {#if stand.zuteilungen > 0}
            <a href={planung.untisDatei(stand.school_year)} download class="btn-text shrink-0 text-sm no-underline" aria-label="Untis-Export herunterladen">Herunterladen</a>
        {/if}
    </AblaufZeile>
    <AblaufZeile titel="Klassen fortschreiben" zustand={naechstes.zustand} text={naechstes.text}>
        {#if stand.klassen > 0}
            <Button variant="text" class="shrink-0 text-sm" aria-label="Klassen fortschreiben" onclick={() => (dialog = "fortschreiben")}>Fortschreiben</Button>
        {/if}
    </AblaufZeile>
</Liste>

{#if dialog === "veroeffentlichen"}
    <VeroeffentlichenDialog {ablauf} {stand} onclose={() => (dialog = null)} />
{:else if dialog === "fortschreiben"}
    <FortschreibenDialog von={stand.school_year} nach={stand.folgejahr} neueKlassen={stand.folgejahr_klassen === 0} {ablauf} onclose={() => (dialog = null)} />
{/if}
