<!-- StundenWahl.svelte – In welcher Stunde, oder von welcher bis zu welcher (Schritt 9): für
     Raumänderung, Weihnachtsfeier und Mitteilung an die Planung gleich, mit denselben Angaben. Beim
     Umschalten fallen die der anderen Art weg. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import SegmentedToggle from "#lib/components/common/SegmentedToggle.svelte";
    import type { Stundenwahl } from "#lib/utils/stundenText.ts";

    interface Props {
        data: Stundenwahl;
    }

    let { data = $bindable() }: Props = $props();

    function umschalten(wert: string): void {
        data.is_single_hour = wert === "einzeln";
        if (data.is_single_hour) {
            data.start_hour = "";
            data.end_hour = "";
        } else {
            data.single_hour = "";
        }
    }
</script>

<div class="space-y-4">
    <SegmentedToggle
        value={data.is_single_hour ? "einzeln" : "spanne"}
        options={[
            { label: "Einzelne Stunde", value: "einzeln" },
            { label: "Von–bis", value: "spanne" },
        ]}
        onchange={umschalten}
    />
    <div class="grid items-start gap-x-4 {data.is_single_hour ? 'sm:grid-cols-2' : 'grid-cols-2'}">
        {#if data.is_single_hour}
            <FloatingLabelInput id="stunde" label="In der Stunde" placeholder="z. B. 3" inputmode="numeric" bind:value={data.single_hour} required />
        {:else}
            <FloatingLabelInput id="von-stunde" label="Von Stunde" placeholder="z. B. 3" inputmode="numeric" bind:value={data.start_hour} required />
            <FloatingLabelInput id="bis-stunde" label="Bis Stunde" placeholder="z. B. 5" inputmode="numeric" bind:value={data.end_hour} required />
        {/if}
    </div>
</div>
