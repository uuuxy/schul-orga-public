<!-- AlleView.svelte – Reiter „Alle" der Seite „Anträge": nachschlagen, auch im Archiv.
     Links die Liste mit Suche, Filtern und Aktionen für angekreuzte Anträge, rechts – sobald ein
     Antrag gewählt ist – dieselbe Detailansicht wie im Eingang. Der gewählte Antrag steht in der
     Adresse (?reiter=alle&antrag=42) und erscheint auch, wenn die Filter ihn gerade nicht zeigen:
     So führen Links aus dem Kalender und nach einer Entscheidung immer zu ihm. -->
<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { page } from "$app/state";
    import { goto } from "$app/navigation";
    import Button from "#lib/components/ui/Button.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import InboxDetail from "#lib/components/inbox/InboxDetail.svelte";
    import AntraegeTabelle from "./AntraegeTabelle.svelte";
    import Filterleiste from "./Filterleiste.svelte";
    import { neuLadenBei } from "#lib/api/live.svelte.ts";
    import { taskService } from "#lib/api/taskService.ts";
    import { antragsliste as liste } from "#lib/state/antragsliste.svelte.ts";
    import { ARCHIV, OHNE_FILTER, schraenktEin } from "./filter";
    import type { Task } from "#lib/models/task.ts";

    const LISTE = "?reiter=alle";

    const gewaehlteId = $derived(Number(page.url.searchParams.get("antrag")) || null);
    let gewaehlt = $state.raw<Task | null>(null);
    let fehlt = $state(false);

    // Lädt beim Öffnen und bei jeder Änderung der Filter.
    $effect(() => void liste.laden());
    const neuLaden = () => void liste.laden();
    onMount(() => neuLadenBei("antraege", neuLaden));

    // Der gewählte Antrag kommt aus der Liste; steht er dort nicht (mehr), einzeln vom Server.
    $effect(() => {
        const id = gewaehlteId;
        const inListe = liste.antraege.find((a) => a.id === id);
        fehlt = false;
        if (id === null || inListe) {
            gewaehlt = inListe ?? null;
            return;
        }
        if (untrack(() => gewaehlt?.id) !== id) gewaehlt = null;
        if (!liste.geladen) return;
        const abbruch = new AbortController();
        taskService
            .get(id, abbruch.signal)
            .then((antrag) => (gewaehlt = antrag))
            .catch(() => {
                if (!abbruch.signal.aborted) fehlt = gewaehlt === null;
            });
        return () => abbruch.abort();
    });

    const oeffnen = (antrag: Task) => goto(`${LISTE}&antrag=${antrag.id}`, { reset: false });

    function umschalten(id: number): void {
        if (!liste.auswahl.delete(id)) liste.auswahl.add(id);
    }

    function alleUmschalten(ids: number[], alleGewaehlt: boolean): void {
        liste.auswahl.clear();
        if (!alleGewaehlt) for (const id of ids) liste.auswahl.add(id);
    }

    const leer = $derived.by(() => {
        if (schraenktEin(liste.filter)) return { icon: "search_off", titel: "Keine Anträge gefunden", hinweis: "Zu dieser Suche und diesen Filtern gibt es hier keinen." } as const;
        if (liste.imArchiv) return { icon: "archive", titel: "Das Archiv ist leer", hinweis: "Entschiedene Anträge kommen nach ihrem Termin von selbst hierher." } as const;
        return { icon: "inbox", titel: "Noch keine Anträge", hinweis: "Sobald jemand einen stellt, steht er hier." } as const;
    });
</script>

<div class="flex min-h-0 flex-1">
    <section class="min-h-0 min-w-0 flex-1 overflow-y-auto px-4 pb-6 md:px-6 {gewaehlteId !== null ? 'max-lg:hidden' : ''}" aria-label="Alle Anträge">
        <!-- Die Filter bleiben beim Scrollen stehen, darin auch die Aktionen für die Auswahl. -->
        <div class="sticky top-0 z-10 -mx-4 bg-surface px-4 pt-3 pb-1 md:-mx-6 md:px-6">
            <Filterleiste ongeaendert={neuLaden} />
        </div>

        {#if liste.fehler}
            <Leerzustand icon="cloud_off" titel="Die Anträge konnten nicht geladen werden" hinweis="Prüfen Sie die Internetverbindung.">
                <Button variant="tonal" onclick={neuLaden}>Erneut versuchen</Button>
            </Leerzustand>
        {:else if !liste.geladen}
            <ul class="mt-2 space-y-2" aria-hidden="true">
                {#each [1, 2, 3, 4, 5] as n (n)}<li class="h-14 animate-pulse rounded-xl bg-on-surface/10"></li>{/each}
            </ul>
        {:else if liste.antraege.length === 0}
            <Leerzustand {...leer}>
                {#if schraenktEin(liste.filter)}
                    <div class="flex flex-wrap justify-center gap-2">
                        <Button variant="tonal" onclick={() => liste.filtern({ ...OHNE_FILTER, status: liste.imArchiv ? ARCHIV : OHNE_FILTER.status })}>Filter zurücksetzen</Button>
                        {#if liste.filter.suche.trim() && !liste.imArchiv}
                            <Button variant="outlined" onclick={() => liste.filtern({ status: ARCHIV })}>Im Archiv suchen</Button>
                        {/if}
                    </div>
                {/if}
            </Leerzustand>
        {:else}
            <div class="mt-1">
                <AntraegeTabelle
                    tasks={liste.antraege}
                    auswahl={!liste.imArchiv}
                    selection={liste.auswahl}
                    selectedId={gewaehlteId}
                    onopen={oeffnen}
                    ontoggleSelection={umschalten}
                    ontoggleAll={alleUmschalten}
                />
            </div>
            <div class="mt-3 flex min-h-12 flex-wrap items-center justify-center gap-x-4 text-sm text-on-surface-variant">
                {#if liste.gesamt > liste.antraege.length}
                    {liste.antraege.length} von {liste.gesamt}
                    {#if liste.mehr}
                        <Button variant="text" onclick={() => liste.weitere()} disabled={liste.laedt}>Weitere anzeigen</Button>
                    {/if}
                {:else}
                    {liste.gesamt === 1 ? "1 Antrag" : `${liste.gesamt} Anträge`}
                {/if}
            </div>
        {/if}
    </section>

    {#if gewaehlteId !== null}
        <section class="min-h-0 w-full overflow-y-auto lg:w-[30rem] lg:shrink-0 lg:border-l lg:border-outline-variant/40 xl:w-[34rem]" aria-label="Gewählter Antrag">
            {#if gewaehlt}
                {#key gewaehlt.id}
                    <InboxDetail task={gewaehlt} zurueck={LISTE} schliessen={LISTE} ondecided={neuLaden} onchanged={neuLaden} />
                {/key}
            {:else if fehlt}
                <Leerzustand icon="search_off" titel="Diesen Antrag gibt es nicht mehr" hinweis="Alte Anträge löscht das Programm nach der eingestellten Frist aus dem Archiv.">
                    <a href={LISTE} class="btn-tonal no-underline">Zur Liste</a>
                </Leerzustand>
            {/if}
        </section>
    {/if}
</div>
