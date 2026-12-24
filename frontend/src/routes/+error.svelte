<!-- Die Fehlerseite: eine Adresse, die es nicht gibt, ein abgelaufener Link oder ein Fehler beim Laden. -->
<script lang="ts">
    import { page } from "$app/state";
    import LinkSeite from "#lib/components/shell/LinkSeite.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";

    const fehlt = $derived(page.status === 404);
    /** Die eigene Meldung eines Links aus einer Mail; „Not Found“ und „Internal Error“ kommen von SvelteKit. */
    const meldung = $derived(/^(Not Found|Internal Error)$/.test(page.error?.message ?? "") ? "" : (page.error?.message ?? ""));
    const titel = $derived(meldung || (fehlt ? "Diese Seite gibt es nicht." : "Da ist etwas schiefgegangen."));
    const hinweis = $derived.by(() => {
        if (!fehlt) return "Bitte versuchen Sie es noch einmal. Hilft das nicht, wenden Sie sich an die Schulleitung.";
        return meldung ? "Mit Ihrem Schulkonto finden Sie Ihre Anträge jederzeit im Programm." : "Vielleicht hat sich die Adresse geändert.";
    });
</script>

<LinkSeite titel={fehlt ? "Seite nicht gefunden" : "Fehler"}>
    <div class="rounded-2xl bg-surface-container-lowest py-6">
        <Leerzustand icon={fehlt ? "search_off" : "error"} {titel} {hinweis}>
            <a href="/" class="btn-primary no-underline">Zur Startseite</a>
        </Leerzustand>
    </div>
</LinkSeite>
