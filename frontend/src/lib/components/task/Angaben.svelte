<!-- Angaben.svelte – was im Antrag steht, überall gleich: in der Detailansicht, bei „Meine
     Freigaben“, auf den Seiten hinter den Links und auf Papier. Kurze Angaben stehen zu zweit
     nebeneinander, sobald der Platz reicht, Freitext über die ganze Breite. -->
<script lang="ts">
    import type { Task } from "#lib/models/task.ts";
    import { angabenAus } from "#lib/utils/angaben.ts";

    let { antrag }: { antrag: Pick<Task, "category" | "description" | "details"> } = $props();
    const angaben = $derived(angabenAus(antrag));
</script>

{#if angaben.length}
    <div class="@container">
        <dl class="grid gap-x-6 gap-y-4 @sm:grid-cols-2">
            {#each angaben as { label, wert, lang } (label)}
                <div class="min-w-0 {lang ? '@sm:col-span-2' : ''}">
                    <dt class="text-xs text-on-surface-variant">{label}</dt>
                    <dd class="mt-0.5 text-sm whitespace-pre-line text-on-surface wrap-anywhere">{wert}</dd>
                </div>
            {/each}
        </dl>
    </div>
{/if}
