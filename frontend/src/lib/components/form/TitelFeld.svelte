<!-- TitelFeld.svelte – der Titel eines Antrags, wo er nicht aus den Angaben folgt. -->
<script lang="ts">
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import { VALIDATION_LIMITS } from "#lib/constants/validation.ts";

    let { value = $bindable(), placeholder }: { value: string; placeholder: string } = $props();
</script>

<FloatingLabelInput id="title" label="Titel" bind:value required maxlength={VALIDATION_LIMITS.TITLE_MAX} {placeholder} />
