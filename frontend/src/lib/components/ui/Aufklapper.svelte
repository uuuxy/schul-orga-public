<!-- Aufklapper.svelte – ein Knopf, hinter dem steht, was man in einer Liste nicht auf den ersten Blick
     braucht: die Angaben eines Antrags, sein Verlauf. Mehrere stehen nebeneinander, ein offener nimmt
     die ganze Breite. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "./Icon.svelte";

    let { titel, children }: { titel: string; children: Snippet } = $props();
</script>

<details class="group open:w-full">
    <summary class="btn-text btn-sm -ml-3 inline-flex cursor-pointer list-none items-center gap-1.5">
        {titel}
        <Icon name="expand_more" groesse={18} class="transition-transform group-open:rotate-180" />
    </summary>
    <div class="mt-3 space-y-4">{@render children()}</div>
</details>
