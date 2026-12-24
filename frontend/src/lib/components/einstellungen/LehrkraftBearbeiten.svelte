<!-- LehrkraftBearbeiten.svelte – Dialog für eine neue oder eine eingetragene Lehrkraft: Adresse,
     Kürzel, Name. Mit einer neuen Adresse bleibt es dieselbe Person, Anträge und Planung kommen mit
     (store/neue_adresse.go). Wer nur aus dem Import der Fächer bekannt ist, hat noch keine; dort bleibt
     das Kürzel, an ihm hängen die Fächer. -->
<script lang="ts">
    import { untrack } from "svelte";
    import type { Lehrkraftwerte } from "#lib/api/einstellungen.ts";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import type { Lehrkraft } from "#lib/models/api.gen.ts";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";

    interface Props {
        /** Fehlt bei einer neuen. */
        lehrkraft?: Lehrkraft;
        onspeichern: (werte: Lehrkraftwerte) => Promise<boolean>;
        onentfernen?: () => void;
        onclose: () => void;
    }

    let { lehrkraft, onspeichern, onentfernen, onclose }: Props = $props();

    // Das Formular startet mit den gespeicherten Werten; der Dialog entsteht je Lehrkraft neu.
    const start = untrack(() => lehrkraft);
    let email = $state(start?.email ?? "");
    let kuerzel = $state(start?.kuerzel ?? "");
    let vorname = $state(start?.vorname ?? "");
    let nachname = $state(start?.nachname ?? "");
    let laeuft = $state(false);
    const neueAdresse = $derived(start?.email && email.trim().toLowerCase() !== start.email);

    async function speichern(): Promise<void> {
        laeuft = true;
        const ok = await onspeichern({ id: start?.id, email: email.trim(), kuerzel: kuerzel.trim().toUpperCase(), vorname: vorname.trim(), nachname: nachname.trim() });
        laeuft = false;
        if (ok) onclose();
    }
</script>

<Dialog titel={start ? "Lehrkraft bearbeiten" : "Lehrkraft hinzufügen"} {onclose} breit>
    <form id="lehrkraft-form" novalidate class="grid gap-4 sm:grid-cols-2" onsubmit={wennVollstaendig(speichern)}>
        <FloatingLabelInput
            id="lehrkraft-email"
            label="E-Mail-Adresse"
            type="email"
            autocomplete="off"
            bind:value={email}
            required
            hint={neueAdresse ? "Anträge und Planung kommen mit. Die Anmeldung geht dann nur noch mit der neuen Adresse." : undefined}
            class="sm:col-span-2"
        />
        <FloatingLabelInput
            id="lehrkraft-kuerzel"
            label="Kürzel"
            autocomplete="off"
            bind:value={kuerzel}
            required
            readonly={start !== undefined && !start.email}
            pattern="[A-Za-zÄÖÜäöü][A-Za-zÄÖÜäöü0-9]*"
            musterMeldung="Bitte nur Buchstaben und Ziffern."
            maxlength={10}
            class="[&_input]:uppercase sm:col-span-2"
        />
        <FloatingLabelInput id="lehrkraft-vorname" label="Vorname (freiwillig)" autocomplete="off" bind:value={vorname} maxlength={80} />
        <FloatingLabelInput id="lehrkraft-nachname" label="Nachname (freiwillig)" autocomplete="off" bind:value={nachname} maxlength={80} />
    </form>
    {#snippet aktionen()}
        {#if onentfernen}
            <Button variant="text" class="mr-auto" onclick={onentfernen} disabled={laeuft}>Entfernen</Button>
        {/if}
        <Button variant="text" onclick={onclose} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" type="submit" form="lehrkraft-form" disabled={laeuft}>Speichern</Button>
    {/snippet}
</Dialog>
