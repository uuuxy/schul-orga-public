<!-- Zaehler.svelte – M3-Plakette (Badge) mit einer Zahl, ab 100 „99+".
     Für Screenreader steht die genaue Zahl mit Bedeutung daneben (`label`),
     die sichtbare Plakette selbst ist dann stumm. -->
<script lang="ts">
    interface Props {
        wert: number;
        /** Bedeutung für Screenreader, z. B. „zur Entscheidung". */
        label?: string;
        /** Zusätzliche Klassen, z. B. zur Positionierung über einem Symbol. */
        class?: string;
    }

    let { wert, label = "", class: klasse = "" }: Props = $props();

    const text = $derived(wert > 99 ? "99+" : String(wert));
</script>

<span
    class="flex h-4 min-w-4 items-center justify-center rounded-full bg-error px-1 text-label-small font-semibold text-on-error {klasse}"
    aria-hidden="true">{text}</span
>{#if label}<span class="sr-only">, {wert} {label}</span>{/if}
