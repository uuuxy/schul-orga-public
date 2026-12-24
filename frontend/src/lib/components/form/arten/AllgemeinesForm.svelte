<!-- AllgemeinesForm.svelte – für Antragsarten ohne eigene Angaben (Sonstiges, Unterrichtsgang und
     was die Schule selbst anlegt): Titel, Klasse, Datum und eine Beschreibung. -->
<script lang="ts">
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import DatumFeld from "#lib/components/form/DatumFeld.svelte";
    import KlassenFeld from "#lib/components/form/KlassenFeld.svelte";
    import TitelFeld from "#lib/components/form/TitelFeld.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import { VALIDATION_LIMITS } from "#lib/constants/validation.ts";
    import type { ArtFormularProps } from "./props";

    let { form }: Omit<ArtFormularProps<object>, "data"> = $props();
</script>

<FormSection title="Worum geht es?" icon="edit_note">
    <TitelFeld bind:value={form.titel} placeholder="z. B. Lesung in der Stadtbücherei" />
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <DatumFeld bind:value={form.datum} />
        <KlassenFeld bind:value={form.klasse} />
    </div>
    <FloatingLabelTextarea
        id="description"
        label="Beschreibung"
        placeholder="Wo, wann, mit wem und was dafür gebraucht wird"
        bind:value={form.beschreibung}
        required
        rows={5}
        maxlength={VALIDATION_LIMITS.DESCRIPTION_MAX}
        showCounter
    />
</FormSection>
