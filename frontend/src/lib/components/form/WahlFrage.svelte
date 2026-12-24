<!-- WahlFrage.svelte – eine Frage im Formular mit wenigen Antworten als Chips. -->
<script lang="ts" generics="T extends string">
    import SegmentedToggle from "#lib/components/common/SegmentedToggle.svelte";

    interface Props {
        frage: string;
        options: readonly { value: T; label: string }[];
        value: T;
        onchange?: (wert: T) => void;
    }

    let { frage, options, value = $bindable(), onchange }: Props = $props();
    const id = $props.id();
</script>

<div role="group" aria-labelledby={id} class="space-y-2">
    <p {id} class="text-sm text-on-surface-variant">{frage}</p>
    <SegmentedToggle {options} bind:value {onchange} />
</div>
