<script lang="ts">
    /**
     * /meine-antraege – die eigenen Anträge der Lehrkraft.
     *
     * Jeder Antrag mit seinem Verlauf, wie eine Sendungsverfolgung: eingereicht →
     * beteiligte Stellen → Schulleitung.
     */
    import { onMount } from "svelte";
    import MeineSeite from "#lib/components/shell/MeineSeite.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import ApprovalTimeline from "#lib/components/task/ApprovalTimeline.svelte";
    import { buildTimeline } from "#lib/components/task/verlauf.ts";
    import Angaben from "#lib/components/task/Angaben.svelte";
    import AnhangListe from "#lib/components/task/AnhangListe.svelte";
    import KommentarFeld from "#lib/components/task/KommentarFeld.svelte";
    import AntragKarteKopf from "#lib/components/task/AntragKarteKopf.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import { anmerkungen } from "#lib/api/anmerkungen.ts";
    import { taskService } from "#lib/api/taskService.ts";
    import { neuLadenBei } from "#lib/api/live.svelte.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import { ansteuern } from "#lib/utils/ansteuern.ts";
    import type { AntragFuerBeteiligte } from "#lib/models/task.ts";
    import { istOffen } from "#lib/types/domain.ts";

    let antraege = $state<AntragFuerBeteiligte[]>([]);
    let laedt = $state(true);
    let fehler = $state<string | null>(null);
    let anfrage = 0;

    /** Beim Auffrischen bleibt die Liste stehen. Es zählt die Antwort auf die letzte Anfrage. */
    async function laden(): Promise<void> {
        const diese = ++anfrage;
        try {
            const neu = await taskService.listMine();
            if (diese !== anfrage) return;
            antraege = neu;
            fehler = null;
        } catch {
            if (diese !== anfrage) return;
            fehler = "Ihre Anträge konnten nicht geladen werden.";
        }
        laedt = false;
    }

    onMount(() => {
        laden();
        return neuLadenBei("antrag_geaendert", laden);
    });

    async function kommentieren(id: number, text: string): Promise<void> {
        await anmerkungen.kommentieren(id, text);
        await laden();
    }

    const laufend = $derived(antraege.filter(istOffen));
    const abgeschlossen = $derived(antraege.filter((a) => !istOffen(a)));

    // Bearbeiten (im Formular, mit dem er gestellt wurde) und Zurückziehen (mit Rückfrage), solange
    // der Server es erlaubt (Rechte „bearbeiten“ und „zurueckziehen“, beide vor der Entscheidung).
    let zurueckziehen = $state<AntragFuerBeteiligte | null>(null);
    let ziehtZurueck = $state(false);

    async function zurueckziehenBestaetigen(): Promise<void> {
        if (!zurueckziehen) return;
        ziehtZurueck = true;
        try {
            await taskService.withdraw(zurueckziehen.id);
            toastState.addToast(`„${zurueckziehen.title}" zurückgezogen`, "success", 3000);
            zurueckziehen = null;
            await laden();
        } catch {
            toastState.addToast("Der Antrag konnte nicht zurückgezogen werden – vielleicht wurde er gerade entschieden.", "error");
            zurueckziehen = null;
            await laden();
        } finally {
            ziehtZurueck = false;
        }
    }
</script>

{#snippet karte(antrag: AntragFuerBeteiligte)}
    <li class="rounded-2xl bg-surface-container-lowest p-4 aria-[current]:ring-2 aria-[current]:ring-primary sm:p-5" {@attach ansteuern(antrag.id)}>
        <AntragKarteKopf {antrag} />
        <div class="mt-4 sm:pl-15">
            <ApprovalTimeline schritte={buildTimeline(antrag)} kompakt />
            <div class="mt-3 flex flex-wrap items-start gap-x-6 gap-y-4">
                <details class="group open:w-full">
                    <summary class="btn-text btn-sm -ml-3 inline-flex cursor-pointer list-none items-center gap-1.5">
                        Angaben
                        <Icon name="expand_more" groesse={18} class="transition-transform group-open:rotate-180" />
                    </summary>
                    <div class="mt-3 space-y-4">
                        <Angaben {antrag} />
                        {#if antrag.attachments.length}<AnhangListe anhaenge={antrag.attachments} />{/if}
                    </div>
                </details>
                {#if antrag.darf.includes("kommentieren")}
                    <KommentarFeld id={antrag.id} kommentieren={(text) => kommentieren(antrag.id, text)} zugeklappt />
                {/if}
            </div>
        </div>
        {#if antrag.darf.includes("bearbeiten") || antrag.darf.includes("zurueckziehen")}
            <div class="mt-4 flex justify-end gap-2">
                {#if antrag.darf.includes("bearbeiten")}
                    <a href="/antrag/{antrag.id}/bearbeiten?zurueck=/meine-antraege" class="btn-text btn-sm inline-flex items-center gap-1.5 no-underline">
                        <Icon name="edit" groesse={18} />
                        Bearbeiten
                    </a>
                {/if}
                {#if antrag.darf.includes("zurueckziehen")}
                    <button type="button" class="btn-text btn-sm inline-flex items-center gap-1.5 text-error" onclick={() => (zurueckziehen = antrag)}>
                        <Icon name="undo" groesse={18} />
                        Zurückziehen
                    </button>
                {/if}
            </div>
        {/if}
    </li>
{/snippet}

<MeineSeite titel="Meine Anträge" untertitel="Wo Ihre Anträge gerade liegen und was entschieden wurde.">
    {#if laedt || fehler}
        <Ladezustand {laedt} {fehler} onerneut={laden} />
    {:else if antraege.length === 0}
        <div class="rounded-2xl bg-surface-container-lowest">
            <Leerzustand icon="list_alt" titel="Sie haben noch keinen Antrag gestellt.">
                <a href="/" class="btn-primary no-underline"><Icon name="add" /> Ersten Antrag stellen</a>
            </Leerzustand>
        </div>
    {:else}
        {@render gruppe("In Bearbeitung", laufend)}
        {@render gruppe("Abgeschlossen", abgeschlossen)}
    {/if}
</MeineSeite>

{#snippet gruppe(titel: string, antraege: AntragFuerBeteiligte[])}
    {#if antraege.length}
        <h2 class="mt-8 mb-3 text-sm font-semibold text-on-surface-variant first:mt-0">{titel} ({antraege.length})</h2>
        <ul class="space-y-3">
            {#each antraege as antrag (antrag.id)}{@render karte(antrag)}{/each}
        </ul>
    {/if}
{/snippet}

{#if zurueckziehen}
    <Dialog
        titel="Antrag zurückziehen?"
        text="„{zurueckziehen.title}“ wird dann nicht weiter bearbeitet. Rückgängig machen lässt sich das nicht, neu stellen können Sie den Antrag jederzeit."
        onclose={() => (zurueckziehen = null)}
    >
        {#snippet aktionen()}
            <button type="button" class="btn-text" onclick={() => (zurueckziehen = null)} disabled={ziehtZurueck}>Abbrechen</button>
            <button type="button" class="btn-text text-error" onclick={zurueckziehenBestaetigen} disabled={ziehtZurueck}>Zurückziehen</button>
        {/snippet}
    </Dialog>
{/if}
