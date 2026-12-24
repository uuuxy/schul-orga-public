<!-- PersonHinzufuegen.svelte – Dialog unter Rollen & Rechte: Adresse und Rolle einer Person, die
     mehr darf als eine Lehrkraft. Hat die Adresse schon eine Rolle, bekommt sie die gewählte. -->
<script lang="ts">
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import SegmentedToggle from "#lib/components/common/SegmentedToggle.svelte";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";
    import { SONDERROLLEN, type Sonderrolle } from "./personen";

    interface Props {
        onspeichern: (adresse: string, rolle: Sonderrolle) => Promise<boolean>;
        onclose: () => void;
    }

    let { onspeichern, onclose }: Props = $props();

    let adresse = $state("");
    let rolle = $state<Sonderrolle>("staff");
    let laeuft = $state(false);

    async function speichern(): Promise<void> {
        laeuft = true;
        const ok = await onspeichern(adresse.trim(), rolle);
        laeuft = false;
        if (ok) onclose();
    }
</script>

<Dialog
    titel="Person hinzufügen"
    text="Mitarbeiter sehen alle Anträge und entscheiden sie. Administratoren machen dazu die Jahresplanung und verwalten die Einstellungen."
    {onclose}
    breit
>
    <form id="person-form" novalidate class="flex flex-col gap-4" onsubmit={wennVollstaendig(speichern)}>
        <FloatingLabelInput id="person-adresse" label="E-Mail-Adresse" type="email" autocomplete="off" bind:value={adresse} required />
        <fieldset class="flex flex-col gap-2">
            <legend class="mb-2 text-sm text-on-surface-variant">Rolle</legend>
            <SegmentedToggle options={SONDERROLLEN} bind:value={rolle} />
        </fieldset>
    </form>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" type="submit" form="person-form" disabled={laeuft}>Hinzufügen</Button>
    {/snippet}
</Dialog>
