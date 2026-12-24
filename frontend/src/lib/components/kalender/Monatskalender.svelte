<!-- Monatskalender.svelte – alle Termine eines Monats für die Schulleitung, auch die aus dem
     Archiv: am großen Bildschirm als Raster, am Handy als Liste. Der Monat steht in der Adresse
     (?monat=2026-12), damit „Zurück“ vom Antrag wieder zu ihm führt. Ohne Monat ist es der
     laufende, und die Liste beginnt heute, wie die Terminübersicht im Google Kalender. -->
<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import { neuLadenBei } from "#lib/api/live.svelte.ts";
    import { termineLaden, type Termin } from "#lib/api/termine.ts";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import { kategorien } from "#lib/state/kategorien.svelte.ts";
    import Monatsraster from "./Monatsraster.svelte";
    import Terminliste from "./Terminliste.svelte";
    import { monatAus, monatsname, tagesname, verschoben, wochen } from "./monat";
    import { abHeute, istOffen, terminTag } from "./terminliste";

    const gewaehlt = $derived(page.url.searchParams.get("monat"));
    const monat = $derived(monatAus(gewaehlt));
    let geladen = $state.raw<{ monat: string; termine: Termin[] } | null>(null);
    let fehler = $state<string | null>(null);
    let tagOffen = $state<string | null>(null);
    let abbruch: AbortController | null = null;

    async function laden(): Promise<void> {
        const dieser = monat;
        const tage = wochen(dieser).flat();
        abbruch?.abort();
        const signal = (abbruch = new AbortController()).signal;
        try {
            geladen = { monat: dieser, termine: await termineLaden(tage[0].iso, tage[tage.length - 1].iso, signal) };
            fehler = null;
        } catch {
            if (!signal.aborted) fehler = "Die Termine konnten nicht geladen werden.";
        }
    }

    $effect(() => void laden());
    onMount(() => neuLadenBei("antraege", laden));

    const termine = $derived(geladen?.monat === monat ? geladen.termine : null);
    const imMonat = $derived((termine ?? []).filter((t) => terminTag(t).startsWith(monat)));
    const liste = $derived(gewaehlt ? imMonat : abHeute(imMonat));
    const arten = $derived([...new Set((termine ?? []).map((t) => t.category))].sort());

    /** Der ganze Monat; ohne Angabe wieder der laufende, von heute an. */
    const zeigen = (neu?: string) =>
        goto(neu ? `?monat=${neu}` : page.url.pathname, { replace: true, reset: false });
</script>

<!-- Wie im Google Kalender: „Heute“, blättern, der Monat. -->
<div class="mb-4 flex items-center gap-2">
    <Button variant="outlined" onclick={() => zeigen()}>Heute</Button>
    <Button variant="icon" aria-label="Vorheriger Monat" title="Vorheriger Monat" onclick={() => zeigen(verschoben(monat, -1))}>
        <Icon name="chevron_left" groesse={24} />
    </Button>
    <Button variant="icon" aria-label="Nächster Monat" title="Nächster Monat" onclick={() => zeigen(verschoben(monat, 1))}>
        <Icon name="chevron_right" groesse={24} />
    </Button>
    <h2 class="ml-1 text-base whitespace-nowrap text-on-surface sm:text-xl" aria-live="polite">{monatsname(monat)}</h2>
</div>

{#if fehler}
    <Ladezustand laedt={false} {fehler} onerneut={laden} />
{:else}
    <div class="max-md:hidden"><Monatsraster {monat} termine={termine ?? []} onmehr={(tag) => (tagOffen = tag)} /></div>
    <div class="md:hidden">
        {#if liste.length < imMonat.length}
            <Button variant="text" class="-ml-3" onclick={() => zeigen(monat)}>Frühere Termine anzeigen</Button>
        {/if}
        {#if termine && liste.length === 0}
            <Leerzustand icon="event_busy" titel={imMonat.length > 0 ? "Keine weiteren Termine in diesem Monat" : "Keine Termine in diesem Monat"} />
        {:else}
            <Terminliste termine={liste} verlinkt titelVersteckt />
        {/if}
    </div>
    {#if arten.length > 0}
        <ul class="mt-4 flex flex-wrap gap-x-5 gap-y-2 text-xs text-on-surface-variant max-md:hidden" aria-label="Farben">
            {#each arten as art (art)}
                <li class="flex items-center gap-1.5"><span class="h-3 w-3 rounded-sm" style:background-color={kategorien.farbe(art)}></span>{art}</li>
            {/each}
            {#if termine?.some(istOffen)}
                <li class="flex items-center gap-1.5"><span class="h-3 w-3 rounded-sm border-2 border-outline"></span>noch nicht entschieden</li>
            {/if}
        </ul>
    {/if}
{/if}

{#if tagOffen}
    {const tag = $derived(tagOffen)}
    <Dialog titel={tagesname(tag)} onclose={() => (tagOffen = null)} breit>
        <div class="max-h-[60vh] overflow-y-auto"><Terminliste termine={(termine ?? []).filter((t) => terminTag(t) === tag)} verlinkt titelVersteckt /></div>
        {#snippet aktionen()}<Button variant="text" onclick={() => (tagOffen = null)}>Schließen</Button>{/snippet}
    </Dialog>
{/if}
