<!-- Die Seite zum Link einer Stelle aus ihrer Mail, ohne Anmeldung: der Antrag mit Verlauf und
     ihrer Antwort, vor und nach der Antwort (Schritt 8). Sie spricht wie eine Stelle: zustimmen
     oder Einwand, entscheiden tut die Schulleitung. -->
<script lang="ts">
    import { refreshAll } from "$app/navigation";
    import { page } from "$app/state";
    import { links } from "#lib/api/links.ts";
    import FreigabeKarte from "#lib/components/freigabe/FreigabeKarte.svelte";
    import LinkSeite from "#lib/components/shell/LinkSeite.svelte";

    let { data } = $props();
    const antrag = $derived(data.antrag);
    const token = $derived(page.params.token ?? "");
</script>

<LinkSeite titel={antrag.title}>
    {#if antrag.beteiligung}
        <FreigabeKarte
            {antrag}
            beteiligung={antrag.beteiligung}
            antworten={(zustimmung, text) => links.antworten(token, zustimmung, text)}
            kommentieren={(text) => links.kommentieren(token, text)}
            geantwortet={refreshAll}
            einzeln
        />
    {/if}
    {#snippet fuss()}
        Alle Anträge, an denen Sie beteiligt sind, finden Sie mit Ihrem Schulkonto unter
        <a href="/meine-freigaben" class="text-primary underline">Meine Freigaben</a>.
    {/snippet}
</LinkSeite>
