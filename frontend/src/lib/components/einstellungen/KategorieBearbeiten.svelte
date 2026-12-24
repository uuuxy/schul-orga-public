<!-- KategorieBearbeiten.svelte – Dialog für eine neue oder eine bestehende Kategorie: Name, Farbe,
     ob ihre Anträge Schultermine sind, und die Stellen, die ein Antrag der Kategorie von Anfang an
     braucht. Hat die Kategorie ein eigenes Formular, bleibt ihr Name, wie er ist, und sie auch. -->
<script lang="ts">
    import { untrack } from "svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import ColorPicker from "#lib/components/common/ColorPicker.svelte";
    import M3Switch from "#lib/components/ui/M3Switch.svelte";
    import KategorieStellen from "./KategorieStellen.svelte";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";
    import type { Kategoriewerte } from "#lib/api/einstellungen.ts";
    import type { Category, Department } from "#lib/models/api.gen.ts";

    interface Props {
        /** Fehlt bei einer neuen Kategorie. */
        kategorie?: Category;
        /** Die Stellen zur Auswahl (Abteilungen der Art „stelle“). */
        stellen: Department[];
        onspeichern: (werte: Kategoriewerte) => Promise<boolean>;
        onloeschen?: () => void;
        onclose: () => void;
    }

    let { kategorie, stellen, onspeichern, onloeschen, onclose }: Props = $props();

    // Das Formular startet mit den gespeicherten Werten; der Dialog entsteht je Kategorie neu.
    const start = untrack(() => kategorie);
    let name = $state(start?.name ?? "");
    let farbe = $state(start?.color ?? "#4285F4");
    let gewaehlt = $state([...(start?.stellen ?? [])]);
    let schultermin = $state(start?.schultermin ?? false);
    let laeuft = $state(false);

    async function speichern(): Promise<void> {
        laeuft = true;
        const ok = await onspeichern({ name: name.trim(), color: farbe, stellen: gewaehlt, schultermin });
        laeuft = false;
        if (ok) onclose();
    }
</script>

<Dialog
    titel={start ? "Kategorie bearbeiten" : "Neue Kategorie"}
    {onclose}
    breit
>
    <form id="kategorie-form" novalidate class="flex flex-col gap-6" onsubmit={wennVollstaendig(speichern)}>
        <FloatingLabelInput id="cat-name-input" label="Name der Kategorie" bind:value={name} placeholder="z. B. Ausflug" required maxlength={60}
            readonly={start?.eigenes_formular} hint={start?.eigenes_formular ? "Hat ein eigenes Formular, deshalb bleibt der Name." : undefined} />
        <ColorPicker bind:value={farbe} />
        <M3Switch id="kategorie-schultermin" bind:checked={schultermin} label="Schultermin: im Kalender-Export und unter „Termine nach Zweig“" />
        <KategorieStellen {stellen} bind:gewaehlt />
    </form>
    {#snippet aktionen()}
        {#if onloeschen}
            <Button variant="text" class="mr-auto" onclick={onloeschen} disabled={laeuft}>Löschen</Button>
        {/if}
        <Button variant="text" onclick={onclose} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" type="submit" form="kategorie-form" disabled={laeuft}>{start ? "Speichern" : "Erstellen"}</Button>
    {/snippet}
</Dialog>
