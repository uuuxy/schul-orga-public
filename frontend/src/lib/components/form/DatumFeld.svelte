<!-- DatumFeld.svelte – Das Datum aller Antragsarten (Schritt 9): eine Beschriftung, immer Pflicht. Fällt es
     auf ein Wochenende, steht das darunter: Meist ist es ein Tippfehler. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import { weekdayShort } from "#lib/utils/taskDate.ts";

    interface Props {
        value: string;
        /** Eine eigene Regel der Antragsart; solange sie verletzt ist, geht der Antrag nicht ab. */
        regel?: string;
    }

    const WOCHENENDE: Record<string, string> = { Sa: "Das ist ein Samstag.", So: "Das ist ein Sonntag." };

    let { value = $bindable(""), regel }: Props = $props();
    const wochenende = $derived(value ? WOCHENENDE[weekdayShort(value)] : undefined);
</script>

<FloatingLabelInput id="date" type="date" label="Datum" bind:value required {regel} hint={wochenende} />
