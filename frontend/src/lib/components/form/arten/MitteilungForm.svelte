<!-- MitteilungForm.svelte – Mitteilung an die Planung: Wer eine Konferenz oder Teamsitzung hat,
     bittet, dafür eingeplant zu werden; wer in einer Stunde nicht vertreten kann, sagt warum. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import DatumFeld from "#lib/components/form/DatumFeld.svelte";
    import StundenWahl from "#lib/components/form/StundenWahl.svelte";
    import WahlFrage from "#lib/components/form/WahlFrage.svelte";
    import FormSection from "#lib/components/ui/FormSection.svelte";
    import type { KonferenzType, PlanungMitteilungDetails } from "#lib/models/task.ts";
    import type { ArtFormularProps } from "./props";

    let { form, data = $bindable() }: ArtFormularProps<PlanungMitteilungDetails> = $props();

    const ANLIEGEN = [
        { value: "bitte_planen", label: "Bitte planen Sie mich" },
        { value: "keine_vertretung", label: "Bitte keine Vertretung" },
    ] as const;

    /** Die Anlässe und was dazu noch gefragt ist. */
    const ANLAESSE: { value: KonferenzType; frage?: string; beispiel?: string }[] = [
        { value: "Notenkonferenz" },
        { value: "Klassenkonferenz", frage: "Welche Klasse?", beispiel: "z. B. 7G, 10a" },
        { value: "Fachkonferenz", frage: "Welches Fach?", beispiel: "z. B. Mathematik" },
        { value: "Stufenkonferenz", frage: "Welche Stufe?", beispiel: "z. B. Jahrgang 5" },
        { value: "Teamsitzung", frage: "Welches Team?", beispiel: "z. B. Jahrgangsteam 7" },
        { value: "Sonstiges", frage: "Welcher Anlass?", beispiel: "z. B. Fortbildung" },
    ];
    const OPTIONEN = ANLAESSE.map(({ value }) => ({ value, label: value }));
    const anlass = $derived(ANLAESSE.find((a) => a.value === data.konferenz_type));
</script>

<FormSection title="Worum geht es?" icon="info">
    <WahlFrage frage="Ihre Bitte" options={ANLIEGEN} bind:value={data.mitteilung_type} />
    {#if data.mitteilung_type === "bitte_planen"}
        <WahlFrage frage="Anlass" options={OPTIONEN} bind:value={data.konferenz_type} onchange={() => (data.konferenz_details = "")} />
        {#if anlass?.frage}
            <FloatingLabelInput
                id="konferenz-details"
                label={anlass.frage}
                placeholder={anlass.beispiel}
                bind:value={data.konferenz_details}
                required={data.konferenz_type === "Sonstiges"}
            />
        {/if}
    {:else}
        <FloatingLabelTextarea id="keine-grund" label="Grund" bind:value={data.keine_vertretung_grund} rows={3} required />
    {/if}
</FormSection>

<FormSection title="Wann" icon="calendar_clock">
    <div class="grid items-start gap-x-4 sm:grid-cols-2">
        <DatumFeld bind:value={form.datum} />
    </div>
    <StundenWahl bind:data />
</FormSection>
