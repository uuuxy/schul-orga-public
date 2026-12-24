<!-- InboxView.svelte – Reiter „Eingang" der Seite „Anträge" (Standard).
     Beantwortet eine Frage: Was muss ich entscheiden, bis wann – und was hängt
     noch bei anderen? Material 3 „Liste und Detail": links die Liste nach Termin
     gruppiert, rechts der gewählte Antrag; am Handy nacheinander. Erledigtes
     verschwindet von selbst; nachschlagen lässt es sich im Reiter „Alle".
     Kopf und Reiter trägt AntraegeSeite.svelte. -->
<script lang="ts">
    import { onMount } from "svelte";
    import { page } from "$app/state";
    import { goto } from "$app/navigation";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { inboxState } from "#lib/state/inboxState.svelte.ts";
    import InboxRow from "./InboxRow.svelte";
    import InboxDetail from "./InboxDetail.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import { nachDringlichkeit } from "./inboxLogic";

    let abstimmungOffen = $state(true);

    onMount(() => inboxState.start());

    const gruppen = $derived(nachDringlichkeit(inboxState.decide));
    const gewaehlteId = $derived(Number(page.url.searchParams.get("antrag")) || null);
    const gewaehlt = $derived(
        gewaehlteId === null
            ? null
            : (inboxState.decide.find((t) => t.id === gewaehlteId) ??
                  inboxState.pending.find((t) => t.id === gewaehlteId) ??
                  null),
    );
    // In der Reihenfolge, in der die Liste sie zeigt – für „nächster Antrag".
    const reihenfolge = $derived([...gruppen.flatMap((g) => g.tasks), ...inboxState.pending]);

    function waehle(id: number | null): void {
        goto(id === null ? "?" : `?antrag=${id}`, { reset: false });
    }

    // Nach einer Entscheidung gleich den nächsten Antrag zeigen – wie beim
    // Abarbeiten eines Posteingangs.
    function entschieden(id: number): void {
        const i = reihenfolge.findIndex((t) => t.id === id);
        const naechster = reihenfolge[i + 1] ?? reihenfolge[i - 1] ?? null;
        inboxState.remove(id);
        waehle(naechster && naechster.id !== id ? naechster.id : null);
    }
</script>

<div class="flex min-h-0 flex-1">
    <!-- Liste -->
    <section
        class="min-h-0 w-full overflow-y-auto px-2 py-3 lg:w-[26rem] lg:shrink-0 lg:border-r lg:border-outline-variant/40 xl:w-[30rem]
            {gewaehlt ? 'hidden lg:block' : ''}"
        aria-label="Anträge im Eingang"
    >
        {#if inboxState.error && !inboxState.loaded}
            <div class="m-2 flex items-center gap-3 rounded-2xl bg-error-container p-4 text-sm text-on-error-container">
                <Icon name="error" groesse={24} />
                <span class="flex-1">{inboxState.error}</span>
                <button type="button" class="btn-text btn-sm" onclick={() => inboxState.refresh()}>Erneut versuchen</button>
            </div>
        {:else if !inboxState.loaded}
            <ul class="space-y-2 p-2" aria-hidden="true">
                {#each [1, 2, 3, 4] as n (n)}
                    <li class="h-16 animate-pulse rounded-2xl bg-on-surface/10"></li>
                {/each}
            </ul>
        {:else}
            <h2 class="px-3 pt-1 pb-2 text-sm font-semibold text-primary">
                Zur Entscheidung <span class="text-on-surface-variant">({inboxState.decideTotal})</span>
            </h2>

            {#if gruppen.length === 0}
                <div class="mx-2 mb-4 flex items-center gap-3 rounded-2xl bg-surface-container p-4 text-sm text-on-surface-variant">
                    <Icon name="task_alt" groesse={24} class="text-primary" />
                    Nichts zu entscheiden. Neue Anträge erscheinen hier von selbst.
                </div>
            {/if}

            {#each gruppen as gruppe (gruppe.id)}
                <h3 class="px-3 pt-3 pb-1 text-xs font-semibold text-on-surface-variant">{gruppe.titel}</h3>
                <ul class="space-y-0.5">
                    {#each gruppe.tasks as task (task.id)}
                        <li><InboxRow {task} selected={task.id === gewaehlteId} art="entscheidung" /></li>
                    {/each}
                </ul>
            {/each}

            {#if inboxState.decideTotal > inboxState.decide.length}
                <p class="px-3 pt-3 text-xs text-on-surface-variant">
                    Es werden die ersten {inboxState.decide.length} angezeigt – alle unter
                    <a href="?reiter=alle" class="text-primary">Alle</a>.
                </p>
            {/if}

            {#if inboxState.pending.length}
                <button
                    type="button"
                    class="mt-5 flex min-h-12 w-full items-center gap-2 rounded-full px-3 py-2 text-left text-sm font-semibold text-on-surface-variant"
                    aria-expanded={abstimmungOffen}
                    onclick={() => (abstimmungOffen = !abstimmungOffen)}
                >
                    <Icon name="expand_more" class="transition-transform duration-200 {abstimmungOffen ? '' : '-rotate-90'}" />
                    <span>In Abstimmung ({inboxState.pending.length}) <span class="font-normal">– liegt noch bei anderen Stellen</span></span>
                </button>
                {#if abstimmungOffen}
                    <ul class="space-y-0.5" aria-label="In Abstimmung">
                        {#each inboxState.pending as task (task.id)}
                            <li><InboxRow {task} selected={task.id === gewaehlteId} art="abstimmung" /></li>
                        {/each}
                    </ul>
                {/if}
            {/if}
        {/if}
    </section>

    <!-- Detail -->
    <section class="min-h-0 flex-1 overflow-y-auto {gewaehlt ? '' : 'hidden lg:block'}" aria-label="Gewählter Antrag">
        {#if gewaehlt}
            {#key gewaehlt.id}
                <InboxDetail task={gewaehlt} ondecided={entschieden} onchanged={() => inboxState.refresh()} />
            {/key}
        {:else if gewaehlteId !== null && inboxState.loaded}
            <Leerzustand
                icon="inbox"
                titel="Dieser Antrag liegt nicht mehr im Eingang."
                hinweis="Vermutlich ist er schon entschieden. Nachschlagen lässt er sich im Reiter „Alle“."
            >
                <a href="?reiter=alle&antrag={gewaehlteId}" class="btn-tonal btn-sm no-underline">Im Reiter „Alle“ suchen</a>
            </Leerzustand>
        {:else}
            <Leerzustand
                icon="left_click"
                titel="Antrag auswählen"
                hinweis="Links stehen alle Anträge, die auf eine Entscheidung warten – die dringendsten oben."
            />
        {/if}
    </section>
</div>
