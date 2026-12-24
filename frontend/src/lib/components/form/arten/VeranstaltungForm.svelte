<!-- VeranstaltungForm.svelte – Konzert, Fest, Vortrag: was und wann, wo und mit welcher Ausstattung.
     Ohne Klasse betrifft sie die ganze Schule. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import DatumFeld from "#lib/components/form/DatumFeld.svelte";
    import KlassenFeld from "#lib/components/form/KlassenFeld.svelte";
    import TitelFeld from "#lib/components/form/TitelFeld.svelte";
    import WahlFrage from "#lib/components/form/WahlFrage.svelte";
    import ZeitFelder from "#lib/components/form/ZeitFelder.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import M3Checkbox from "#lib/components/ui/M3Checkbox.svelte";
    import M3FilterChip from "#lib/components/ui/M3FilterChip.svelte";
    import type { EventDetails } from "#lib/models/task.ts";
    import type { ArtFormularProps } from "./props";

    let { form, data = $bindable() }: ArtFormularProps<EventDetails> = $props();

    const ORTE = [
        { label: "Aula", value: "Aula" },
        { label: "Studiobühne", value: "Studiobühne (B020)" },
        { label: "Anderer Ort", value: "Sonstiges" },
    ];
    const LAPTOP = [
        { label: "Keiner", value: "none" },
        { label: "Bild", value: "video" },
        { label: "Bild und Ton", value: "video_audio" },
    ];
</script>

<FormSection title="Was und wann" icon="event_note">
    <TitelFeld bind:value={form.titel} placeholder="z. B. Sommerkonzert" />
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <DatumFeld bind:value={form.datum} />
        <KlassenFeld bind:value={form.klasse} pflicht={false} />
    </div>
    <ZeitFelder bind:stunden={data.school_hours} bind:von={data.time_start} bind:bis={data.time_end} />
    <FloatingLabelInput id="companions" label="Mitwirkende Kolleginnen und Kollegen" placeholder="z. B. MÜL, MEI" bind:value={data.companions} maxlength={200} />
    <M3Checkbox id="press_needed" name="press_needed" bind:checked={data.press_needed}>
        <span class="block">Presse informieren</span>
        <span class="mt-0.5 block text-sm text-on-surface-variant">Die Stelle für Presse und Öffentlichkeit bekommt den Antrag zur Kenntnis.</span>
    </M3Checkbox>
</FormSection>

<FormSection title="Ort" icon="location_on">
    <WahlFrage frage="Wo findet sie statt?" options={ORTE} bind:value={data.location} />
    {#if data.location === "Sonstiges"}
        <FloatingLabelInput id="location_other_input" label="Welcher Ort?" placeholder="z. B. Sporthalle" bind:value={data.location_other} required />
    {/if}
</FormSection>

<FormSection title="Ausstattung" icon="build" hinweis="Nur, was Sie brauchen.">
    <div class="grid grid-cols-2 items-start gap-x-4 gap-y-6 sm:grid-cols-3">
        <FloatingLabelInput id="resources_chairs" type="number" min="0" label="Stühle" placeholder="Anzahl" bind:value={data.resources.chairs} />
        <FloatingLabelInput id="resources_mics" type="number" min="0" label="Mikrofone" placeholder="Anzahl" bind:value={data.resources.microphones} />
        <div class="max-sm:col-span-2">
            <FloatingLabelInput id="resources_other" label="Sonstiges" placeholder="z. B. Bühnenlicht" bind:value={data.resources.other} />
        </div>
    </div>
    <div role="group" aria-label="Präsentationstechnik" class="space-y-2">
        <p class="text-sm text-on-surface-variant">Präsentationstechnik</p>
        <div class="flex flex-wrap gap-x-2 gap-y-4">
            <M3FilterChip label="Beamer" bind:selected={data.resources.beamer} />
            <M3FilterChip label="Smartboard" bind:selected={data.resources.smartboard} />
        </div>
    </div>
    <WahlFrage frage="Laptop" options={LAPTOP} bind:value={data.resources.laptop_audio} />
</FormSection>
