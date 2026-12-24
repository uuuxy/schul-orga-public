<!-- TagesexkursionForm.svelte – mit der Klasse den ganzen Tag unterwegs: wann und wer, wohin, warum,
     dazu die beiden Bestätigungen, die der Server verlangt (task_validation.go). -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import DatumFeld from "#lib/components/form/DatumFeld.svelte";
    import KlassenFeld from "#lib/components/form/KlassenFeld.svelte";
    import ZeitFelder from "#lib/components/form/ZeitFelder.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import M3Checkbox from "#lib/components/ui/M3Checkbox.svelte";
    import { VALIDATION_LIMITS } from "#lib/constants/validation.ts";
    import type { WanderzettelDetails } from "#lib/models/task.ts";
    import type { ArtFormularProps } from "./props";

    let { form, data = $bindable() }: ArtFormularProps<WanderzettelDetails> = $props();
</script>

<FormSection title="Wann und wer" icon="calendar_clock">
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <DatumFeld bind:value={form.datum} />
        <KlassenFeld bind:value={form.klasse} />
    </div>
    <ZeitFelder bind:stunden={data.school_hours} bind:von={data.start_time} bind:bis={data.end_time} />
    <FloatingLabelInput id="companions" label="Begleitpersonen" placeholder="z. B. Frau Berg, Herr Tal" bind:value={data.companions} maxlength={200} />
</FormSection>

<FormSection title="Wohin" icon="location_on">
    <FloatingLabelInput
        id="destination"
        label="Zielort"
        placeholder="z. B. Senckenberg Museum"
        bind:value={data.destination}
        required
        maxlength={VALIDATION_LIMITS.DESTINATION_MAX}
    />
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <FloatingLabelInput id="transport" label="Verkehrsmittel" placeholder="z. B. Bahn, Bus" bind:value={data.transport} maxlength={100} />
        <FloatingLabelInput
            id="cost"
            label="Kosten"
            placeholder="z. B. 12,50"
            bind:value={data.cost}
            maxlength={VALIDATION_LIMITS.COST_MAX}
            pattern={"^\\d+([,.]\\d{1,2})?$"}
            musterMeldung="Bitte einen Betrag wie 12,50 eingeben."
            inputmode="decimal"
            suffix="€"
        />
    </div>
</FormSection>

<FormSection title="Ziel und Hinweise" icon="notes" hinweis="Bitte keine personenbezogenen Daten von Schülerinnen und Schülern oder Dritten eintragen.">
    <FloatingLabelTextarea
        id="pedagogical_goal"
        label="Pädagogisches Ziel"
        bind:value={data.pedagogical_goal}
        rows={3}
        maxlength={VALIDATION_LIMITS.PEDAGOGICAL_GOAL_MAX}
        showCounter
    />
    <FloatingLabelTextarea
        id="notes"
        label="Hinweise"
        placeholder="z. B. ob Nachmittagsunterricht ausfällt, wo Vertretungsmaterial liegt"
        bind:value={data.notes}
        rows={3}
        maxlength={VALIDATION_LIMITS.NOTES_MAX}
        showCounter
    />
</FormSection>

<FormSection title="Bestätigungen" icon="checklist">
    <div class="space-y-3">
        <M3Checkbox id="compliance_qualifications" name="compliance" bind:checked={form.complianceVerified} required>
            Nötige Qualifikationen sind vorhanden, z. B. Rettungsschein oder Kletterschein. *
        </M3Checkbox>
        <M3Checkbox id="compliance_schedule" name="schedule" bind:checked={form.scheduleMatched} required>
            <span class="block">Der Termin ist mit dem Klassenarbeitsplan abgeglichen. *</span>
            <span class="mt-0.5 block text-sm text-on-surface-variant">Bei gemischten Gruppen mit den Plänen aller Stufen.</span>
        </M3Checkbox>
    </div>
</FormSection>
