<!-- UnterrichtsbesuchForm.svelte – Besuch bei einer LiV: was und wann, wer dabei ist, die Räume
     für Besprechung und Seminar, wer informiert ist. Drei Unterrichtstage Vorlauf verlangt der
     Server (task_validation.go), das Datumsfeld sagt es gleich. -->
<script lang="ts">
    import { untrack } from "svelte";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import DatumFeld from "#lib/components/form/DatumFeld.svelte";
    import KlassenFeld from "#lib/components/form/KlassenFeld.svelte";
    import WahlFrage from "#lib/components/form/WahlFrage.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import M3Checkbox from "#lib/components/ui/M3Checkbox.svelte";
    import { VALIDATION_LIMITS } from "#lib/constants/validation.ts";
    import type { UnterrichtsbesuchDetails } from "#lib/models/task.ts";
    import { fristFehler } from "#lib/utils/ubValidation.ts";
    import type { ArtFormularProps } from "./props";

    let { form, data = $bindable() }: ArtFormularProps<UnterrichtsbesuchDetails> = $props();

    const ANLASS = [
        { value: "unterrichtsbesuch", label: "Unterrichtsbesuch" },
        { value: "staatsexamen", label: "Staatsexamen" },
    ] as const;
    const UNTERRICHT = [
        { value: "regulaer", label: "Regulärer Unterricht" },
        { value: "ausserplanmaessig", label: "Außerplanmäßig" },
    ] as const;
    const INFORMIERT = [
        { value: "ja", label: "Ja" },
        { value: "nicht_noetig", label: "Nicht nötig" },
    ] as const;

    // Beim Bearbeiten gilt die Frist nur für einen neuen Termin.
    const bisher = untrack(() => (form.antragId === null ? "" : form.datum));
    const fristverletzung = $derived(form.datum === bisher ? "" : fristFehler(form.datum));
</script>

<FormSection title="Der Besuch" icon="school" hinweis="Bitte für jeden Besuch einen eigenen Antrag stellen.">
    <WahlFrage frage="Anlass" options={ANLASS} bind:value={data.visit_mode} />
    <WahlFrage frage="Unterricht" options={UNTERRICHT} bind:value={data.ub_type} />
    <FloatingLabelInput id="ub-liv-name" label="Name der LiV" bind:value={data.liv_name} required />
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <DatumFeld bind:value={form.datum} regel={fristverletzung} />
        <KlassenFeld bind:value={form.klasse} />
        <FloatingLabelInput id="ub-stunde" label="Unterrichtsstunde" placeholder="z. B. 3" bind:value={data.ub_stunde} required />
        <FloatingLabelInput id="ub-classroom" label="Unterrichtsraum" placeholder="z. B. R203" bind:value={data.classroom} required />
    </div>
</FormSection>

<FormSection title="Wer dabei ist" icon="groups" hinweis="In welchen Stunden müssen die Lehrkräfte dafür frei sein?">
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <p class="self-center px-4 text-sm text-on-surface max-sm:hidden">{data.liv_name || "Die LiV"}</p>
        <FloatingLabelInput id="ub-part-liv-stunde" label="Stunden der LiV" placeholder="z. B. 3-4" bind:value={data.liv.stunde} />
        <FloatingLabelInput id="ub-part-mentor-name" label="Mentorin oder Mentor" bind:value={data.mentor.name} />
        <FloatingLabelInput id="ub-part-mentor-stunde" label="Stunden der Mentorin / des Mentors" placeholder="z. B. 3-4" bind:value={data.mentor.stunde} />
        <FloatingLabelInput id="ub-part-additional-name" label="Weitere Lehrkraft (optional)" bind:value={data.additional_teacher.name} />
        <FloatingLabelInput id="ub-part-additional-stunde" label="Stunden der weiteren Lehrkraft" placeholder="z. B. 5" bind:value={data.additional_teacher.stunde} />
    </div>
</FormSection>

<FormSection title="Besprechung und Seminar" icon="meeting_room" hinweis="Nur, wenn Sie dafür Räume brauchen.">
    <div class="grid items-start gap-x-4 gap-y-6 sm:grid-cols-2">
        <FloatingLabelInput id="ub-besprechungsraum" label="Besprechungsraum" placeholder="z. B. R101" bind:value={data.besprechungsraum} />
        <FloatingLabelInput id="ub-besprechung-stunde" label="Besprechung in Stunde" placeholder="z. B. 5-6" bind:value={data.besprechung_stunde} />
        <FloatingLabelInput id="ub-seminarraum" label="Raum der Seminarsitzung" placeholder="z. B. Aula" bind:value={data.seminarraum} />
        <FloatingLabelInput id="ub-seminar-stunde" label="Seminarsitzung in Stunde" placeholder="z. B. 7-8" bind:value={data.seminar_stunde} />
    </div>
</FormSection>

<FormSection title="Organisation" icon="checklist">
    <WahlFrage frage="Sind Hausmeister, Technik-AG und andere informiert?" options={INFORMIERT} bind:value={data.hausmeister_informiert} />
    <FloatingLabelTextarea
        id="ub-bemerkungen"
        label="Bemerkungen und Hinweise"
        placeholder="Bitte keine personenbezogenen Daten von Schülerinnen und Schülern oder Dritten"
        bind:value={data.bemerkungen}
        rows={4}
        maxlength={VALIDATION_LIMITS.NOTES_MAX}
        showCounter
    />
    <div class="space-y-3">
        <M3Checkbox id="classes-informed" name="classes-informed" bind:checked={data.classes_informed} required>
            Auch indirekt betroffene Klassen sind von mir informiert. *
        </M3Checkbox>
        <M3Checkbox id="colleagues-informed" name="colleagues-informed" bind:checked={data.colleagues_informed} required>
            Auch indirekt betroffene Kolleginnen und Kollegen sind von mir informiert. *
        </M3Checkbox>
    </div>
</FormSection>
