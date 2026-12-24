<!-- Ladezustand.svelte – das Gegenstück zum Leerzustand: Was eine Liste zeigt, solange nichts da
     ist. Platzhalter beim Laden, sonst der Fehler mit „Erneut versuchen“. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";

    interface Props {
        laedt: boolean;
        fehler: string | null;
        /** Liefert es ein Promise, steht bis dahin wieder der Platzhalter da: Man sieht, dass etwas passiert. */
        onerneut: () => unknown;
    }

    let { laedt, fehler, onerneut }: Props = $props();
    let versucht = $state(false);

    async function erneut(): Promise<void> {
        versucht = true;
        try {
            await onerneut();
        } finally {
            versucht = false;
        }
    }
</script>

{#if laedt || versucht}
    <div role="status" class="space-y-3">
        <span class="sr-only">Wird geladen …</span>
        {#each [1, 2, 3] as n (n)}
            <div class="h-28 animate-pulse rounded-2xl bg-on-surface/10"></div>
        {/each}
    </div>
{:else if fehler}
    <div role="alert" class="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-2xl bg-error-container p-4 text-sm text-on-error-container">
        <Icon name="error" groesse={24} />
        <span class="flex-1 basis-40">{fehler}</span>
        <button type="button" class="btn-text btn-sm text-on-error-container" onclick={erneut}>Erneut versuchen</button>
    </div>
{/if}
