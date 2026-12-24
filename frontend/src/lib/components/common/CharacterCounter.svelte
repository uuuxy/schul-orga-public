<!-- CharacterCounter.svelte – Zeichenzähler für Texteingabefelder. -->
<script lang="ts">
    let {
        current = 0,
        max,
        warningThreshold = 0.9,
    }: {
        current: number;
        max: number;
        warningThreshold?: number;
    } = $props();

    let isWarning = $derived(current >= max * warningThreshold);
    let isOver = $derived(current > max);
</script>

<span
    class="text-xs transition-colors {isOver
        ? 'text-error font-semibold'
        : isWarning
          ? 'text-warning'
          : 'text-on-surface-variant/60'}"
>
    {current}/{max}
</span>
