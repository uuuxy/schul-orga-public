<!-- AssistentSchritte.svelte – Wo die Lehrkraft im Assistenten steht. Breit: alle Schritte als
     Links (gespeichert ist ohnehin alles). Schmal: „Schritt 2 von 5“ mit M3-Fortschrittsbalken. -->
<script lang="ts">
    import { SCHRITTE, type SchrittId } from "./schritte";

    let { aktuell }: { aktuell: SchrittId } = $props();
    const index = $derived(SCHRITTE.findIndex((s) => s.id === aktuell));
</script>

<nav aria-label="Schritte" class="px-4 pt-4 md:px-6">
    <div class="md:hidden">
        <p class="text-sm text-on-surface-variant">Schritt {index + 1} von {SCHRITTE.length}</p>
        <div class="mt-2 h-1 w-full overflow-hidden rounded-full bg-surface-container-highest" aria-hidden="true">
            <div class="h-full rounded-full bg-primary transition-[width] duration-150" style="width: {((index + 1) / SCHRITTE.length) * 100}%"></div>
        </div>
    </div>
    <ol class="hidden flex-wrap items-center gap-1 md:flex">
        {#each SCHRITTE as s, i (s.id)}
            <li class="flex items-center gap-1">
                <a href="?schritt={s.id}" aria-current={s.id === aktuell ? "step" : undefined}
                    class="flex items-center gap-2 rounded-full py-1.5 pl-1.5 pr-3 text-sm
                        {s.id === aktuell ? 'bg-secondary-container font-medium text-on-secondary-container' : 'text-on-surface-variant hover:bg-on-surface/8'}">
                    <span class="flex h-6 w-6 items-center justify-center rounded-full text-label-small font-bold
                        {i <= index ? 'bg-primary text-on-primary' : 'bg-surface-container-highest text-on-surface-variant'}">{i + 1}</span>
                    {s.titel}
                </a>
                {#if i < SCHRITTE.length - 1}
                    <span class="h-px w-6 bg-outline-variant" aria-hidden="true"></span>
                {/if}
            </li>
        {/each}
    </ol>
</nav>
