<!-- EinladungDialog.svelte – die Abfrage starten und alle einladen, oder an fehlende Abgaben
     erinnern. Der Testmodus ist eingeschaltet: Mails verschickt nur, wer ihn ausschaltet und die
     Rückfrage bestätigt. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import M3Switch from "#lib/components/ui/M3Switch.svelte";
    import type { Ablauf, Versand } from "#lib/models/api.gen.ts";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";
    import { todayISO } from "#lib/utils/taskDate.ts";
    import { anzahl, empfaenger, empfaengerText, hatAbgegeben } from "./ablaufTexte";
    import { einladung, erinnerung, tagInTagen } from "./vorgaben";
    import type { Steuerung } from "./useJahresstand.svelte";

    interface Props {
        art: "start" | "erinnern";
        ablauf: Steuerung;
        stand: Ablauf;
        onclose: () => void;
    }

    let { art, ablauf, stand, onclose }: Props = $props();

    // svelte-ignore state_referenced_locally (der Dialog wird je Art neu geöffnet)
    const start = art === "start";
    let frist = $state(tagInTagen(21));
    // svelte-ignore state_referenced_locally (das Schuljahr wechselt nicht, solange er offen ist)
    let text = $state((start ? einladung : erinnerung)(stand.school_year));
    let testmodus = $state(true);

    const an = $derived(start ? stand.lehrkraefte : stand.lehrkraefte.filter((l) => !hatAbgegeben(l)));

    function meldung(v: Versand): string {
        const mails = testmodus ? "Testmodus, keine E-Mail verschickt." : `${anzahl(v.gesendet, "E-Mail", "E-Mails")} verschickt.`;
        return start ? `Abfrage gestartet. ${mails}` : mails;
    }

    async function senden() {
        if (!testmodus) {
            const ja = await bestaetigen({
                titel: `E-Mail an ${anzahl(empfaenger(an).mitAdresse, "Lehrkraft", "Lehrkräfte")} senden?`,
                text: "Sie gehen sofort raus und lassen sich nicht zurückholen.",
                bestaetigen: "Senden"
            });
            if (!ja) return;
        }
        const jahr = stand.school_year;
        const schritt = () => (start ? planung.starteAbfrage(jahr, { frist, text, testmodus }) : planung.erinnere(jahr, text, testmodus));
        if (await ablauf.ausfuehren(schritt, meldung)) onclose();
    }
</script>

<Dialog
    titel={start ? `Einsatzwünsche ${stand.school_year} abfragen` : "An fehlende Abgaben erinnern"}
    text={start ? "Bis zur Frist können alle Lehrkräfte ihre Einsatzwünsche eintragen und ändern." : undefined}
    {onclose}
    breit
>
    <form id="einladung-form" novalidate class="flex flex-col gap-5" onsubmit={wennVollstaendig(senden)}>
        {#if start}
            <FloatingLabelInput id="abfrage-frist" label="Frist" type="date" bind:value={frist} min={todayISO()} required hint="Gilt bis zum Ende des Tages." />
        {/if}
        <M3Switch id="planung-testmodus" bind:checked={testmodus} label="Testmodus: keine E-Mails senden" />
        {#if !testmodus}
            <FloatingLabelTextarea
                id="einladung-text"
                label="E-Mail-Text"
                rows={9}
                bind:value={text}
                required
                hint="[Frist] wird zum Datum. Unter dem Text steht ein Knopf zu den Einsatzwünschen."
            />
            <p class="text-sm text-on-surface-variant">{empfaengerText(an)}</p>
        {/if}
    </form>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose} disabled={ablauf.arbeitet}>Abbrechen</Button>
        <Button variant="text" type="submit" form="einladung-form" disabled={ablauf.arbeitet}>{start ? "Abfrage starten" : "Erinnern"}</Button>
    {/snippet}
</Dialog>
