<!-- RaumaenderungForm.svelte – eine Stunde in einen anderen Raum legen: wann und mit welcher Klasse,
     dann in welchen Raum und warum. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import DatumFeld from "#lib/components/form/DatumFeld.svelte";
    import KlassenFeld from "#lib/components/form/KlassenFeld.svelte";
    import StundenWahl from "#lib/components/form/StundenWahl.svelte";
    import WahlFrage from "#lib/components/form/WahlFrage.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import type { RaumAenderungDetails } from "#lib/models/task.ts";
    import type { ArtFormularProps } from "./props";

    let { form, data = $bindable() }: ArtFormularProps<RaumAenderungDetails> = $props();

    const RAUMARTEN = [
        { value: "Klassenraum", label: "Klassenraum" },
        { value: "Fachraum", label: "Fachraum" },
    ] as const;
</script>

<FormSection title="Wann und wer" icon="calendar_clock">
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <DatumFeld bind:value={form.datum} />
        <KlassenFeld bind:value={form.klasse} />
    </div>
    <StundenWahl bind:data />
</FormSection>

<FormSection title="Neuer Raum" icon="meeting_room">
    <WahlFrage frage="Was für ein Raum soll es sein?" options={RAUMARTEN} bind:value={data.new_room_type} />
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <FloatingLabelInput
            id="neuer-raum"
            label="Wunschraum (optional)"
            placeholder={data.new_room_type === "Fachraum" ? "z. B. Chemie 1" : "z. B. R205"}
            bind:value={data.new_room_name}
        />
        <FloatingLabelInput id="raum-reason" label="Grund" placeholder="z. B. Klausur, Beamer defekt" bind:value={data.reason} required />
    </div>
</FormSection>
