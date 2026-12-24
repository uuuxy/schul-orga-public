<!-- Zweigtermine.svelte – Die Schultermine nach Zweig, wie die Terminübersicht im Google Kalender:
     von heute an, nach Monaten. Für die Zweigleitung („Mein Zweig“) und die Schulleitung („Termine
     nach Zweig“); wessen Zweige jemand sieht, entscheidet der Server. -->
<script lang="ts">
    import { onMount } from "svelte";
    import { neuLadenBei } from "#lib/api/live.svelte.ts";
    import { zweigtermineLaden, type Zweigtermine } from "#lib/api/termine.ts";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import M3FilterChip from "#lib/components/ui/M3FilterChip.svelte";
    import { todayISO } from "#lib/utils/taskDate.ts";
    import Terminliste from "./Terminliste.svelte";
    import { inZweigen } from "./terminliste";

    /** Für die Schulleitung führt jede Zeile zum Antrag. */
    let { verlinkt = false }: { verlinkt?: boolean } = $props();

    let von = $state(todayISO());
    let bis = $state("");
    let gewaehlt = $state<string[]>([]);
    let daten = $state.raw<Zweigtermine | null>(null);
    let fehler = $state<string | null>(null);
    let anfrage = 0;

    async function laden(): Promise<void> {
        const diese = ++anfrage;
        try {
            const neu = await zweigtermineLaden(von || todayISO(), bis);
            if (diese !== anfrage) return; // inzwischen gilt ein anderer Zeitraum
            daten = neu;
            fehler = null;
        } catch {
            if (diese === anfrage) fehler = "Die Termine konnten nicht geladen werden.";
        }
    }

    onMount(() => {
        laden();
        return neuLadenBei("antraege", laden);
    });

    const termine = $derived(inZweigen(daten?.termine ?? [], gewaehlt));
    const zweige = $derived(daten?.zweige ?? []);
    const zweignamen = $derived(zweige.map((z) => z.name).join(", "));

    function umschalten(id: string): void {
        gewaehlt = gewaehlt.includes(id) ? gewaehlt.filter((z) => z !== id) : [...gewaehlt, id];
    }
</script>

{#if daten && zweige.length === 0}
    <Leerzustand
        icon="account_tree"
        titel="Sie sind bei keinem Zweig als Zweigleitung eingetragen"
        hinweis="Das ändert die Schulleitung unter Einstellungen → Abteilungen, dort steht auch die Vertretung."
    />
{:else}
    {#if !verlinkt && zweignamen}
        <p class="mb-4 text-sm text-on-surface-variant">Schultermine für {zweignamen} und die ganze Schule</p>
    {/if}
    <div class="flex flex-wrap items-center gap-x-6 gap-y-4">
        {#if zweige.length > 1}
            <div role="group" aria-label="Zweig" class="flex flex-wrap items-center gap-x-2 gap-y-4">
                {#each zweige as zweig (zweig.id)}
                    <M3FilterChip label={zweig.name} selected={gewaehlt.includes(zweig.id)} onclick={() => umschalten(zweig.id)} />
                {/each}
            </div>
        {/if}
        <!-- Unter 9 rem schnitte das Symbol im Feld das Datum ab, dann stehen die Felder untereinander. -->
        <div class="grid w-full max-w-sm grid-cols-[repeat(auto-fit,minmax(9rem,1fr))] gap-3" role="group" aria-label="Zeitraum">
            <FloatingLabelInput id="termine-von" type="date" label="Von" bind:value={von} onchange={laden} />
            <FloatingLabelInput id="termine-bis" type="date" label="Bis" bind:value={bis} onchange={laden} />
        </div>
    </div>

    {#if fehler || !daten}
        <Ladezustand laedt={!fehler} {fehler} onerneut={laden} />
    {:else if termine.length === 0}
        <Leerzustand icon="event_busy" titel="Keine Schultermine in diesem Zeitraum" hinweis="Sobald jemand einen Ausflug oder eine Veranstaltung beantragt, steht sie hier." />
    {:else}
        <div class="mt-6"><Terminliste {termine} {verlinkt} /></div>
    {/if}
{/if}
