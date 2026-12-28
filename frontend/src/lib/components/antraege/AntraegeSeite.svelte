<!-- AntraegeSeite.svelte – /dashboard: ein Menüpunkt „Anträge", zwei Reiter.

     Eingang (Standard): was zu entscheiden ist – abarbeiten.
     Alle: Liste mit Suche, Filtern und Archiv – nachschlagen.

     Ein Klick auf einen Antrag öffnet in beiden Reitern dieselbe Detailansicht
     rechts (InboxDetail); einzelne Anträge werden nur dort entschieden.
     Reiter und Antrag stehen in der Adresse: ?reiter=alle&antrag=42.
     Früher waren das zwei Menüpunkte mit zwei Bedienungen (docs/ERLEDIGT.md, Schritt 2). -->
<script lang="ts">
    import { page } from "$app/state";
    import PageHeader from "#lib/components/shell/PageHeader.svelte";
    import Reiter from "#lib/components/shell/Reiter.svelte";
    import InboxView from "#lib/components/inbox/InboxView.svelte";
    import AlleView from "./AlleView.svelte";
    import Mailhinweis from "./Mailhinweis.svelte";
    import { inboxState } from "#lib/state/inboxState.svelte.ts";
    import { antragsliste } from "#lib/state/antragsliste.svelte.ts";

    const reiter = $derived(page.url.searchParams.get("reiter") === "alle" ? "alle" : "eingang");
    const detailOffen = $derived(page.url.searchParams.has("antrag"));

    const eintraege = $derived([
        {
            href: "/dashboard",
            label: "Eingang",
            aktiv: reiter === "eingang",
            zaehler: inboxState.decideTotal,
            zaehlerLabel: "zur Entscheidung",
        },
        { href: "/dashboard?reiter=alle", label: "Alle", aktiv: reiter === "alle" },
    ]);

    const untertitel = $derived.by(() => {
        if (reiter === "alle") {
            return antragsliste.imArchiv ? "Im Archiv: erledigte Anträge" : "Nachschlagen, was läuft und was entschieden ist";
        }
        if (!inboxState.loaded) return "Wird geladen …";
        const teile = [`${inboxState.decideTotal} zur Entscheidung`];
        if (inboxState.pending.length) teile.push(`${inboxState.pending.length} in Abstimmung`);
        return teile.join(" · ");
    });
</script>

<!-- Am Handy zeigt das Detail den ganzen Platz; Kopf und Reiter treten zurück. -->
<div class="contents {detailOffen ? 'max-lg:hidden' : ''}">
    <PageHeader title="Anträge" subtitle={untertitel}>
        <Reiter {eintraege} label="Ansicht der Anträge" />
    </PageHeader>
    <Mailhinweis />
</div>

{#if reiter === "alle"}
    <AlleView />
{:else}
    <InboxView />
{/if}
