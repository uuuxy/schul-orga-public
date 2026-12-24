<!-- WeihnachtsfeierForm.svelte – eine Klasse feiert: wann, wer, in welchen Stunden und wo. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import DatumFeld from "#lib/components/form/DatumFeld.svelte";
    import KlassenFeld from "#lib/components/form/KlassenFeld.svelte";
    import StundenWahl from "#lib/components/form/StundenWahl.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import type { WeihnachtsfeierDetails } from "#lib/models/task.ts";
    import type { ArtFormularProps } from "./props";

    let { form, data = $bindable() }: ArtFormularProps<WeihnachtsfeierDetails> = $props();
</script>

<FormSection title="Wann, wer und wo" icon="calendar_clock">
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <DatumFeld bind:value={form.datum} />
        <KlassenFeld bind:value={form.klasse} />
    </div>
    <StundenWahl bind:data />
    <FloatingLabelInput id="xmas-room" label="Raum" placeholder="z. B. 201 oder Aula" bind:value={data.room} required />
</FormSection>
