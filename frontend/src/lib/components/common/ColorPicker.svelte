<!-- ColorPicker.svelte – Farbauswahl-Komponente. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    /**
     * @component ColorPicker
     * Wiederverwendbare Farbpaletten-Komponente im Material Design 3 Stil.
     * Zeigt eine klappbare Farbliste mit vordefinierten Hex-Farben.
     */

    let {
        value = $bindable("#4285F4"),
    }: {
        value?: string;
    } = $props();

    const COLORS = [
        "#D32F2F",
        "#C2185B",
        "#7B1FA2",
        "#512DA8",
        "#1976D2",
        "#0288D1",
        "#0097A7",
        "#00796B",
        "#388E3C",
        "#689F38",
        "#AFB42B",
        "#FBC02D",
        "#FFA000",
        "#F57C00",
        "#E64A19",
        "#5D4037",
        "#616161",
        "#455A64",
        // Neon / Vibrants
        "#FF1744",
        "#F50057",
        "#D500F9",
        "#651FFF",
        "#3D5AFE",
        "#2979FF",
        "#00B0FF",
        "#00E5FF",
        "#1DE9B6",
        "#00E676",
        "#76FF03",
        "#C6FF00",
        "#FFEA00",
        "#FFC400",
        "#FF9100",
        "#FF3D00",
    ];

    let isOpen = $state(false);

    /** Das Häkchen ist schwarz oder weiß, je nachdem, was auf der Farbe besser zu sehen ist. */
    function haekchenfarbe(hex: string): string {
        const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
        return 0.2126 * r + 0.7152 * g + 0.0722 * b > 150 ? "#000000" : "#ffffff";
    }
</script>

<div class="w-full">
    <span class="mb-2 block text-sm text-on-surface-variant">Farbe</span>

    <div class="overflow-hidden rounded-xl border border-outline-variant">
        <!-- Gewählte Farbe; ein Tipp klappt die Auswahl auf. -->
        <button
            type="button"
            class="w-full flex items-center gap-3 p-3 transition-colors text-left"
            aria-expanded={isOpen}
            onclick={() => (isOpen = !isOpen)}
        >
            <div
                class="w-8 h-8 rounded-full border-2 border-on-surface shadow-sm"
                style="background-color: {value}"
            ></div>
            <span class="flex-1 text-sm text-on-surface font-medium">
                {isOpen ? "Farbe auswählen" : "Farbe ändern"}
            </span>
            <Icon name="expand_more" class="text-on-surface-variant transition-[rotate] duration-200 {isOpen ? 'rotate-180' : ''}" />
        </button>

        <!-- Die Farben: 32 px mit 16 px Abstand, so gehören jeder ihre 48 px Tippfläche. -->
        {#if isOpen}
            <div class="flex flex-wrap gap-4 p-4 pt-2">
                {#each COLORS as c (c)}
                    <button
                        type="button"
                        class="tippflaeche w-8 h-8 rounded-full border-2 transition-colors duration-150 hover:scale-110 shadow-sm {value === c
                            ? 'border-on-surface scale-110'
                            : 'border-transparent'}"
                        style="background-color: {c}; color: {haekchenfarbe(c)}"
                        onclick={() => {
                            value = c;
                            isOpen = false;
                        }}
                        aria-label="Farbe {c}"
                        aria-pressed={value === c}
                        title={c}
                    >
                        {#if value === c}
                            <Icon name="check" class="mx-auto block" />
                        {/if}
                    </button>
                {/each}
            </div>
        {/if}
    </div>
</div>
