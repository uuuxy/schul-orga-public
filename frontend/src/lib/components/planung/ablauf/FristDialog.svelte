<!-- FristDialog.svelte – die Frist der laufenden Abfrage ändern oder eine beendete wieder öffnen. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import type { Ablauf } from "#lib/models/api.gen.ts";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";
    import { todayISO } from "#lib/utils/taskDate.ts";
    import { fristTag } from "./ablaufTexte";
    import { tagInTagen } from "./vorgaben";
    import type { Steuerung } from "./useJahresstand.svelte";

    let { ablauf, stand, onclose }: { ablauf: Steuerung; stand: Ablauf; onclose: () => void } = $props();

    // svelte-ignore state_referenced_locally (Anfangswerte; der Dialog wird jedes Mal neu geöffnet)
    const laeuft = stand.abfrage.laeuft;
    // svelte-ignore state_referenced_locally
    let frist = $state(laeuft && stand.abfrage.frist ? fristTag(stand.abfrage.frist) : tagInTagen(7));

    async function speichern() {
        const geklappt = await ablauf.ausfuehren(
            () => planung.setzeFrist(stand.school_year, frist),
            () => (laeuft ? "Frist geändert." : "Abfrage wieder geöffnet.")
        );
        if (geklappt) onclose();
    }
</script>

<Dialog titel={laeuft ? "Frist ändern" : "Abfrage wieder öffnen"} text="Es geht keine E-Mail raus." {onclose} breit>
    <form id="frist-form" novalidate onsubmit={wennVollstaendig(speichern)}>
        <FloatingLabelInput id="abfrage-frist" label="Frist" type="date" bind:value={frist} min={todayISO()} required hint="Gilt bis zum Ende des Tages." />
    </form>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose} disabled={ablauf.arbeitet}>Abbrechen</Button>
        <Button variant="text" type="submit" form="frist-form" disabled={ablauf.arbeitet}>{laeuft ? "Speichern" : "Öffnen"}</Button>
    {/snippet}
</Dialog>
