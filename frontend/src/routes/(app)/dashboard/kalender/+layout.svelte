<script lang="ts">
    /**
     * /dashboard/kalender – was wann stattfindet. Zwei Reiter (M3 Secondary
     * Tabs): die Monatsansicht und die Liste der Termine nach Zweig, dieselbe
     * wie „Mein Zweig" der Zweigleitung.
     */
    import type { Snippet } from "svelte";
    import { page } from "$app/state";
    import PageHeader from "#lib/components/shell/PageHeader.svelte";
    import Reiter from "#lib/components/shell/Reiter.svelte";

    let { children }: { children: Snippet } = $props();

    const pfad = $derived(page.url.pathname.replace(/\/$/, ""));
    const monat = $derived(pfad === "/dashboard/kalender");
    const eintraege = $derived([
        { href: "/dashboard/kalender", label: "Monat", aktiv: monat },
        { href: "/dashboard/kalender/zweige", label: "Termine nach Zweig", aktiv: pfad === "/dashboard/kalender/zweige" },
    ]);
</script>

<PageHeader title="Kalender" subtitle={monat ? "Was wann stattfindet, dazu was noch nicht entschieden ist" : "Schultermine, von heute an"}>
    <Reiter {eintraege} label="Kalenderansicht" />
</PageHeader>

<div class="flex-1 overflow-y-auto px-4 py-4 md:px-6">
    {@render children()}
</div>
