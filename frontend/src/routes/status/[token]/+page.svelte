<!-- Die Seite zum Status-Link aus der Eingangsbestätigung, ohne Anmeldung: was beantragt ist und wie
     weit es ist. Verlauf und Anhänge liefert der Server hier nicht, die stehen unter „Meine Anträge“. -->
<script lang="ts">
    import LinkSeite from "#lib/components/shell/LinkSeite.svelte";
    import AntragInhalt from "#lib/components/task/AntragInhalt.svelte";
    import AntragKarteKopf from "#lib/components/task/AntragKarteKopf.svelte";

    let { data } = $props();
    const antrag = $derived(data.antrag);
</script>

<LinkSeite titel={antrag.title}>
    <div class="space-y-5 rounded-2xl bg-surface-container-lowest p-4 sm:p-6">
        <AntragKarteKopf {antrag} ebene={1} />
        {#if antrag.rejection_reason}
            <div class="rounded-2xl bg-error-container p-4 text-sm text-on-error-container">
                <p class="font-semibold">Begründung der Schulleitung</p>
                <p class="mt-1 whitespace-pre-line">{antrag.rejection_reason}</p>
            </div>
        {/if}
        <AntragInhalt {antrag} />
    </div>
    {#snippet fuss()}
        Den ganzen Verlauf sehen Sie mit Ihrem Schulkonto unter
        <a href="/meine-antraege" class="text-primary underline">Meine Anträge</a>.
    {/snippet}
</LinkSeite>
