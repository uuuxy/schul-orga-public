<!-- FortschreibenDialog.svelte – „Klassen fortschreiben“: die Klassen und Kurse eines Schuljahres
     eine Stufe höher ins nächste übernehmen, auf Wunsch mit ihren Zuteilungen. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import M3Switch from "#lib/components/ui/M3Switch.svelte";
    import type { Fortschreibung } from "#lib/models/api.gen.ts";
    import { anzahl } from "./ablaufTexte";
    import type { Steuerung } from "./useJahresstand.svelte";

    interface Props {
        von: string;
        nach: string;
        /** Das neue Schuljahr hat noch keine Klassen; sonst bleiben seine, wie sie sind. */
        neueKlassen: boolean;
        ablauf: Steuerung;
        onclose: () => void;
    }

    let { von, nach, neueKlassen, ablauf, onclose }: Props = $props();
    let zuteilungen = $state(true);

    function meldung(f: Fortschreibung): string {
        const kurse = f.kurse > 0 ? ` und ${anzahl(f.kurse, "Kurs", "Kurse")}` : "";
        const teile = [`${anzahl(f.klassen, "Klasse", "Klassen")}${kurse} angelegt`];
        if (zuteilungen) teile.push(`${anzahl(f.zuteilungen, "Zuteilung", "Zuteilungen")} übernommen`);
        if (f.ausgelassen) teile.push(`${f.ausgelassen} ohne passende Klasse`);
        return `${nach}: ${teile.join(", ")}.`;
    }

    async function fortschreiben() {
        if (await ablauf.ausfuehren(() => planung.schreibeFort(von, zuteilungen), meldung)) onclose();
    }
</script>

<Dialog
    titel="Klassen aus {von} fortschreiben"
    text={neueKlassen
        ? `Jede Klasse rückt für ${nach} eine Stufe auf, die Kurse aus Q1/Q2 laufen in Q3/Q4 weiter. Die Jahrgänge 5, 7, 11 und 12 beginnen neu, mit so vielen Klassen und Kursen wie bisher.`
        : `${nach} hat schon Klassen, sie bleiben unverändert. Zuteilungen kommen nur dorthin, wo noch niemand steht.`}
    {onclose}
    breit
>
    <M3Switch id="fortschreiben-zuteilungen" bind:checked={zuteilungen} label="Zuteilungen mitnehmen: Wer eine Klasse hat, behält sie" />
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose} disabled={ablauf.arbeitet}>Abbrechen</Button>
        <Button variant="text" onclick={fortschreiben} disabled={ablauf.arbeitet || (!neueKlassen && !zuteilungen)}>Fortschreiben</Button>
    {/snippet}
</Dialog>
