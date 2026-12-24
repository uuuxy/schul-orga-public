<!-- AbteilungBearbeiten.svelte – Person und Vertretung einer Abteilung, bei einer Stelle dazu, ob sie
     Anträge nur zur Kenntnis bekommt. Beide Adressen bekommen die Mails der Stelle und können für
     sie antworten (docs/ERLEDIGT.md, Schritt 8). -->
<script lang="ts">
    import { untrack } from "svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import M3Switch from "#lib/components/ui/M3Switch.svelte";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import type { Department } from "#lib/models/api.gen.ts";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";

    interface Props {
        abteilung: Department;
        onspeichern: (abteilung: Department) => Promise<boolean>;
        /** Nur für Stellen: Zweige tragen die Zuständigkeit nach der Klasse. */
        onloeschen?: () => void;
        onclose: () => void;
    }

    let { abteilung, onspeichern, onloeschen, onclose }: Props = $props();

    // Das Formular startet mit den gespeicherten Werten; der Dialog entsteht je Abteilung neu.
    const start = untrack(() => abteilung);
    let person = $state(start.manager_email);
    let vertretung = $state(start.vertretung_email);
    let zurKenntnis = $state(start.zur_kenntnis);
    let laeuft = $state(false);
    const neuePerson = $derived(start.manager_email && person.trim() && person.trim().toLowerCase() !== start.manager_email.toLowerCase());

    async function speichern(): Promise<void> {
        laeuft = true;
        const ok = await onspeichern({ ...abteilung, manager_email: person.trim(), vertretung_email: vertretung.trim(), zur_kenntnis: zurKenntnis });
        laeuft = false;
        if (ok) onclose();
    }
</script>

<Dialog titel={abteilung.name} text={abteilung.description} {onclose} breit>
    <form id="abteilung-form" novalidate class="flex flex-col gap-4" onsubmit={wennVollstaendig(speichern)}>
        <FloatingLabelInput id="abteilung-person" label="Person (E-Mail)" type="email" bind:value={person} hint={neuePerson ? "Offene Anfragen gehen beim Speichern an diese Adresse." : undefined} />
        <FloatingLabelInput id="abteilung-vertretung" label="Vertretung (E-Mail)" type="email" bind:value={vertretung} />
        {#if abteilung.art !== "zweig"}
            <M3Switch id="abteilung-kenntnis" bind:checked={zurKenntnis} label="Bekommt Anträge nur zur Kenntnis" />
        {/if}
    </form>
    {#snippet aktionen()}
        {#if onloeschen}
            <Button variant="text" class="mr-auto" onclick={onloeschen} disabled={laeuft}>Löschen</Button>
        {/if}
        <Button variant="text" onclick={onclose} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" type="submit" form="abteilung-form" disabled={laeuft}>Speichern</Button>
    {/snippet}
</Dialog>
