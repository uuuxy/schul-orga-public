<!-- SchrittStunden.svelte – Deputat und Reduzierung. Das Soll rechnet der Server.
     Textfelder mit Dezimaltastatur statt type="number": Safari verwirft dort ein Komma still. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import { stundenText } from "../stundenText";
    import { deputatFehler, reduzierungFehler, stundenAusText, stundenFuerFeld } from "./anzeige";
    import type { Einsatzwuensche } from "./useEinsatzwuensche.svelte";

    let { ew }: { ew: Einsatzwuensche } = $props();
    // Einmal aus den geladenen Angaben; danach schreibt nur dieses Formular.
    // svelte-ignore state_referenced_locally
    let deputatText = $state(stundenFuerFeld(ew.stunden.deputat));
    // svelte-ignore state_referenced_locally
    let reduzierungText = $state(stundenFuerFeld(ew.stunden.reduzierung || null));
    let fehlerDeputat = $state("");
    let fehlerReduzierung = $state("");

    // Eingabefehler stehen am Feld; gespeichert wird nur, was passt.
    function pruefenUndSpeichern() {
        const deputat = stundenAusText(deputatText);
        const reduzierung = stundenAusText(reduzierungText);
        fehlerDeputat = deputatFehler(deputat);
        fehlerReduzierung = reduzierungFehler(reduzierung, deputat);
        if (fehlerDeputat || fehlerReduzierung) return;
        ew.stunden.deputat = deputat;
        ew.stunden.reduzierung = reduzierung ?? 0;
        void ew.speichereStunden();
    }
</script>

<p class="mb-6 max-w-prose text-sm text-on-surface-variant">
    Ihr Deputat sind die Pflichtstunden Ihrer Stelle; eine Reduzierung gibt es etwa für Personalrat oder
    Schwerbehinderung. Daraus ergibt sich Ihr Soll, und die nächsten Schritte zeigen, wie weit Ihre Wünsche reichen.
</p>
<div class="grid max-w-xl gap-4 sm:grid-cols-2">
    <FloatingLabelInput id="deputat" label="Deputat (Stunden)" inputmode="decimal" autocomplete="off"
        bind:value={deputatText} error={fehlerDeputat} disabled={ew.readOnly} onblur={pruefenUndSpeichern} />
    <FloatingLabelInput id="reduzierung" label="Reduzierung (Stunden)" inputmode="decimal" autocomplete="off"
        bind:value={reduzierungText} error={fehlerReduzierung} disabled={ew.readOnly} onblur={pruefenUndSpeichern} />
    <FloatingLabelInput id="grund" label="Grund der Reduzierung" class="sm:col-span-2" maxlength={200}
        bind:value={ew.stunden.grund} disabled={ew.readOnly} onblur={pruefenUndSpeichern} />
</div>
<p class="mt-6 text-base text-on-surface" aria-live="polite">
    Ihr Soll: <strong>{stundenText(ew.soll)} Std.</strong>
</p>
