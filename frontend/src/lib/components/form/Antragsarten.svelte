<!-- Antragsarten.svelte – der erste Schritt zum Antrag: Worum geht es? Jede Art ist ein Link auf ihr
     Formular (/?art=…), „Zurück“ führt wieder hierher. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import { antragsart } from "#lib/constants/categories.ts";

    let { arten }: { arten: string[] } = $props();
</script>

<ul class="grid gap-3 sm:grid-cols-2" aria-label="Antragsarten">
    {#each arten as name (name)}
        {const { icon, text } = $derived(antragsart(name))}
        <li>
            <a
                href="/?art={encodeURIComponent(name)}"
                aria-label={name}
                class="m3-state flex h-full min-h-18 items-center gap-4 rounded-2xl border border-outline-variant/60 bg-surface-container-lowest px-4 py-3 text-on-surface no-underline"
            >
                <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-secondary-container text-on-secondary-container">
                    <Icon name={icon} groesse={24} />
                </span>
                <span class="min-w-0">
                    <span class="block text-base font-medium wrap-break-word">{name}</span>
                    {#if text}<span class="block text-sm text-on-surface-variant">{text}</span>{/if}
                </span>
            </a>
        </li>
    {/each}
</ul>
