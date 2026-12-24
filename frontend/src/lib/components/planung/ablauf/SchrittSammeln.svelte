<!-- SchrittSammeln.svelte – Schritt 2 der Planungsseite: die Abfrage der Einsatzwünsche starten und
     beenden, ihre Frist, wer schon abgegeben hat, die Erinnerung und alle Angaben als Tabelle. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import type { Ablauf } from "#lib/models/api.gen.ts";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import { abfrageStand, abgabenStand, anzahl, fristText, hatAbgegeben } from "./ablaufTexte";
    import AblaufZeile from "./AblaufZeile.svelte";
    import AbgabenDialog from "./AbgabenDialog.svelte";
    import EinladungDialog from "./EinladungDialog.svelte";
    import FristDialog from "./FristDialog.svelte";
    import type { Steuerung } from "./useJahresstand.svelte";

    let { ablauf, stand }: { ablauf: Steuerung; stand: Ablauf } = $props();

    let dialog = $state<"start" | "erinnern" | "frist" | "abgaben" | null>(null);
    const schliessen = () => (dialog = null);

    const abfrage = $derived(abfrageStand(stand));
    const abgaben = $derived(abgabenStand(stand));
    const fehlen = $derived(stand.lehrkraefte.filter((l) => !hatAbgegeben(l)).length);

    async function beenden() {
        const ja = await bestaetigen({
            titel: "Abfrage beenden?",
            text: "Ab sofort kann niemand mehr Einsatzwünsche eintragen oder ändern. Sie können die Abfrage wieder öffnen.",
            bestaetigen: "Beenden"
        });
        if (ja) await ablauf.ausfuehren(() => planung.beendeAbfrage(stand.school_year), () => "Abfrage beendet.");
    }
</script>

<Liste titel="2. Wünsche sammeln" hinweis="Lehrkräfte tragen ihre Einsatzwünsche selbst ein.">
    <AblaufZeile titel="Abfrage" zustand={abfrage.zustand} text={abfrage.text}>
        {#if stand.abfrage.laeuft}
            <Button variant="text" class="shrink-0 text-sm" aria-label="Abfrage beenden" disabled={ablauf.arbeitet} onclick={beenden}>Beenden</Button>
        {:else if !stand.veroeffentlicht_am}
            {#if stand.abfrage.frist}
                <Button variant="text" class="shrink-0 text-sm" aria-label="Abfrage wieder öffnen" onclick={() => (dialog = "frist")}>Wieder öffnen</Button>
            {:else}
                <Button variant="text" class="shrink-0 text-sm" aria-label="Abfrage starten" onclick={() => (dialog = "start")}>Starten</Button>
            {/if}
        {/if}
    </AblaufZeile>
    {#if stand.abfrage.laeuft && stand.abfrage.frist}
        <AblaufZeile titel="Frist" icon="event" text={fristText(stand.abfrage.frist)}>
            <Button variant="text" class="shrink-0 text-sm" aria-label="Frist ändern" onclick={() => (dialog = "frist")}>Ändern</Button>
        </AblaufZeile>
    {/if}
    <AblaufZeile titel="Abgaben" zustand={abgaben.zustand} text={abgaben.text}>
        <Button variant="text" class="shrink-0 text-sm" aria-label="Abgaben ansehen" onclick={() => (dialog = "abgaben")}>Ansehen</Button>
    </AblaufZeile>
    {#if stand.abfrage.laeuft && fehlen > 0}
        <AblaufZeile titel="Erinnerung" icon="mail" text="{anzahl(fehlen, 'Abgabe fehlt', 'Abgaben fehlen')} noch">
            <Button variant="text" class="shrink-0 text-sm" aria-label="An fehlende Abgaben erinnern" onclick={() => (dialog = "erinnern")}>Erinnern</Button>
        </AblaufZeile>
    {/if}
    <AblaufZeile titel="Alle Angaben" icon="table_chart" text="Als Tabelle für Excel, eine Zeile je Lehrkraft">
        <a href={planung.einsatzwuenscheDatei(stand.school_year)} download class="btn-text shrink-0 text-sm no-underline" aria-label="Alle Angaben herunterladen">Herunterladen</a>
    </AblaufZeile>
</Liste>

{#if dialog === "start" || dialog === "erinnern"}
    <EinladungDialog art={dialog} {ablauf} {stand} onclose={schliessen} />
{:else if dialog === "frist"}
    <FristDialog {ablauf} {stand} onclose={schliessen} />
{:else if dialog === "abgaben"}
    <AbgabenDialog {stand} onclose={schliessen} />
{/if}
