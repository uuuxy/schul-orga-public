<!-- SegmentedToggle.svelte – eine Wahl aus wenigen, als Chips (Material 3 Filter chips mit
     einfacher Auswahl): die gewählte mit Häkchen im Secondary Container, für Screenreader in
     aria-pressed. Aussehen und Tippfläche wie M3FilterChip (.m3-chip, components.css). -->
<script lang="ts" generics="T extends string">
    import Icon from "#lib/components/ui/Icon.svelte";
    interface Option {
        value: T;
        label: string;
    }

    let {
        options,
        value = $bindable(),
        onchange,
    }: {
        options: readonly Option[];
        value: T;
        onchange?: (val: T) => void;
    } = $props();
</script>

<div class="flex flex-wrap gap-x-2 gap-y-4">
    {#each options as option (option.value)}
        <button
            type="button"
            class="m3-chip"
            aria-pressed={value === option.value}
            onclick={() => {
                value = option.value;
                onchange?.(option.value);
            }}
        >
            {#if value === option.value}
                <Icon name="check" groesse={18} class="-ml-2" />
            {/if}
            <span>{option.label}</span>
        </button>
    {/each}
</div>
