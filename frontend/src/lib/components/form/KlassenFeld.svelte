<!-- KlassenFeld.svelte – Das Klassenfeld aller Antragsarten (Schritt 9): eine Bauart, eine
     Beschriftung, mehrere Klassen durch Komma getrennt. Klassen 7 bis 10 brauchen den Zweig
     (G, R, H), sonst findet der Antrag keine Zweigleitung (Backend: domain/zweige.go). -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import { VALIDATION_LIMITS } from "#lib/constants/validation.ts";
    import { validateClassInput } from "#lib/utils/validation.ts";

    interface Props {
        value: string;
        /** Ohne Klasse geht es nur, wo der Antrag die ganze Schule betrifft (Veranstaltung). */
        pflicht?: boolean;
    }

    let { value = $bindable(""), pflicht = true }: Props = $props();
</script>

<FloatingLabelInput
    id="class"
    label={pflicht ? "Klasse / Kurs" : "Klasse / Kurs (leer: ganze Schule)"}
    placeholder="z. B. 7G oder 5a, 6b"
    bind:value
    required={pflicht}
    maxlength={VALIDATION_LIMITS.CLASS_MAX}
    regel={validateClassInput(value ?? "") ?? ""}
/>
