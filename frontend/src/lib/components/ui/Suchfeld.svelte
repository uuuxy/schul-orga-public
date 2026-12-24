<!-- Suchfeld.svelte – ein Suchfeld nach Material 3 (Search bar): rund, mit Lupe und einem
     Platzhalter, der sagt, wonach man suchen kann. -->
<script lang="ts">
    import Icon from "./Icon.svelte";

    interface Props {
        value: string;
        /** Name für Screenreader, etwa „Lehrkraft suchen“. */
        label: string;
        platzhalter: string;
        class?: string;
    }

    let { value = $bindable(), label, platzhalter, class: className = "" }: Props = $props();
</script>

<label class="relative block {className}">
    <span class="sr-only">{label}</span>
    <Icon name="search" class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-on-surface-variant" />
    <input
        type="search"
        placeholder={platzhalter}
        class="h-12 w-full rounded-full border-0 bg-surface-container-high pr-4 pl-10 text-base text-on-surface placeholder:text-on-surface-variant"
        bind:value
    />
</label>
