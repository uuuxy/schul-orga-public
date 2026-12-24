<!-- VeroeffentlichenDialog.svelte – die Planung veröffentlichen, auf Wunsch mit einer E-Mail an das
     Kollegium. Von sich aus geht keine raus. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import M3Switch from "#lib/components/ui/M3Switch.svelte";
    import type { Ablauf, Versand } from "#lib/models/api.gen.ts";
    import { anzahl, empfaengerText } from "./ablaufTexte";
    import type { Steuerung } from "./useJahresstand.svelte";

    let { ablauf, stand, onclose }: { ablauf: Steuerung; stand: Ablauf; onclose: () => void } = $props();
    let mail = $state(false);

    const offen = $derived(stand.stunden_bedarf - stand.stunden_verteilt);
    const meldung = (v: Versand) =>
        `Planung ${stand.school_year} veröffentlicht${mail ? `, ${anzahl(v.gesendet, "E-Mail", "E-Mails")} verschickt` : ""}.`;

    async function veroeffentlichen() {
        if (await ablauf.ausfuehren(() => planung.veroeffentliche(stand.school_year, mail), meldung)) onclose();
    }
</script>

<Dialog
    titel="Planung {stand.school_year} veröffentlichen?"
    text="{offen > 0 ? `${anzahl(offen, 'Stunde ist', 'Stunden sind')} noch nicht verteilt. ` : ''}Alle Lehrkräfte sehen dann unter „Mein Unterricht“ ihre Klassen, spätere Änderungen im Cockpit auch. Die Abfrage der Einsatzwünsche endet."
    {onclose}
    breit
>
    <M3Switch id="veroeffentlichen-mail" bind:checked={mail} label="Das Kollegium per E-Mail benachrichtigen" />
    {#if mail}
        <p class="mt-2 text-sm text-on-surface-variant">{empfaengerText(stand.lehrkraefte)}</p>
    {/if}
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose} disabled={ablauf.arbeitet}>Abbrechen</Button>
        <Button variant="text" onclick={veroeffentlichen} disabled={ablauf.arbeitet}>{mail ? "Veröffentlichen und senden" : "Veröffentlichen"}</Button>
    {/snippet}
</Dialog>
