<!-- InboxDetail.svelte – Die Detailansicht eines Antrags, in beiden Reitern
     („Eingang" und „Alle") dieselbe: Angaben, Anhänge, Verlauf, interne Notizen –
     und unten fest, was jetzt zu tun ist (entscheiden, wieder öffnen, aus dem
     Archiv holen). Gedruckt wird nicht diese Ansicht, sondern AntragDruck. -->
<script lang="ts">
    import { anmerkungen } from "#lib/api/anmerkungen.ts";
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { Task } from "#lib/models/task.ts";
    import { TaskStatus, istOffen } from "#lib/types/domain.ts";
    import { getTaskDateISO } from "#lib/utils/taskDate.ts";
    import AntragKopf from "./AntragKopf.svelte";
    import AntragAbschluss from "./AntragAbschluss.svelte";
    import AntragDruck from "./AntragDruck.svelte";
    import ApprovalTimeline from "#lib/components/task/ApprovalTimeline.svelte";
    import Angaben from "#lib/components/task/Angaben.svelte";
    import AnhangListe from "#lib/components/task/AnhangListe.svelte";
    import InterneNotizen from "#lib/components/task/InterneNotizen.svelte";
    import KommentarFeld from "#lib/components/task/KommentarFeld.svelte";
    import StellenBeteiligen from "#lib/components/antraege/StellenBeteiligen.svelte";
    import { nichtErreicht, objectionReasons, objections, sinceLabel, waitingFor } from "./inboxLogic";
    import { buildTimeline } from "#lib/components/task/verlauf.ts";

    interface Props {
        task: Task;
        /** Nach einer Statusänderung (genehmigt, abgelehnt, wieder geöffnet). */
        ondecided: (id: number, status: TaskStatus) => void;
        /** Nach einem Kommentar, beteiligten Stellen oder „Aus dem Archiv holen": neu laden. */
        onchanged: () => void;
        /** Ziel des Zurück-Pfeils am Handy (die Liste des Reiters). */
        zurueck?: string;
        /** Wenn gesetzt: Schließen-Knopf am großen Bildschirm (Reiter „Alle"). */
        schliessen?: string;
    }

    let { task, ondecided, onchanged, zurueck = "?", schliessen }: Props = $props();

    const termin = $derived(getTaskDateISO(task));
    const einwaende = $derived(objections(task));
    const begruendungen = $derived(objectionReasons(task));
    const unerreicht = $derived(nichtErreicht(task));
    const wartet = $derived(task.status === TaskStatus.PendingApproval ? waitingFor(task) : null);
    const schritte = $derived(buildTimeline(task));

    let freigaben = $state(false);

    async function kommentieren(text: string): Promise<void> {
        await anmerkungen.kommentieren(task.id, text);
        onchanged();
    }
</script>

<article class="flex min-h-full flex-col" aria-labelledby="antrag-titel">
    <AntragKopf
        {task}
        {termin}
        {zurueck}
        {schliessen}
        onfreigaben={() => (freigaben = true)}
        {onchanged}
    />

    <!-- Inhalt -->
    <div class="flex-1 space-y-6 px-4 py-5 md:px-6">
        {#if einwaende.length && istOffen(task)}
            <div class="flex gap-3 rounded-2xl bg-error-container p-4 text-on-error-container">
                <Icon name="report" groesse={24} />
                <div class="text-sm">
                    <p class="font-semibold">Einwand: {einwaende.join(", ")}</p>
                    {#each begruendungen as begruendung (begruendung)}<p class="mt-1">{begruendung}</p>{/each}
                    <p class="mt-1">Abgelehnt ist damit nichts – die Entscheidung liegt bei der Schulleitung.</p>
                </div>
            </div>
        {/if}

        {#if unerreicht.length}
            <div class="flex gap-3 rounded-2xl bg-error-container p-4 text-on-error-container">
                <Icon name="report" groesse={24} />
                <div class="text-sm">
                    {#each unerreicht as b (b.id)}<p class="font-semibold">Die E-Mail an {b.role} ({b.email}) kam nicht an.</p>{/each}
                    <p class="mt-1">
                        Bitte korrigieren Sie die Adresse unter Einstellungen → Abteilungen. Die Anfrage geht dann von selbst an die neue.
                    </p>
                </div>
            </div>
        {/if}

        {#if wartet && wartet.stellen.length}
            <div class="flex gap-3 rounded-2xl bg-surface-container-high p-4 text-on-surface">
                <Icon name="hourglass_top" groesse={24} class="text-on-surface-variant" />
                <p class="text-sm">
                    Wartet auf <span class="font-semibold">{wartet.stellen.join(", ")}</span>{#if wartet.seitTagen !== null}&nbsp;{sinceLabel(wartet.seitTagen)}{/if}.
                    Sobald alle geantwortet haben, kommt der Antrag zur Entscheidung.
                </p>
            </div>
        {/if}

        <Angaben antrag={task} />

        {#if task.attachments?.length}
            <section aria-labelledby="anhaenge">
                <h3 id="anhaenge" class="mb-2 text-sm font-semibold text-on-surface-variant">Anhänge</h3>
                <AnhangListe anhaenge={task.attachments} />
            </section>
        {/if}

        <section aria-labelledby="verlauf">
            <h3 id="verlauf" class="mb-3 text-sm font-semibold text-on-surface-variant">Verlauf</h3>
            <ApprovalTimeline {schritte} />
            <div class="mt-4"><KommentarFeld id={task.id} {kommentieren} /></div>
        </section>

        <InterneNotizen taskId={task.id} notizen={task.internal_notes ?? ""} />
    </div>

    <AntragAbschluss {task} {ondecided} {onchanged} />
</article>

{#if freigaben}
    <StellenBeteiligen
        {task}
        onclose={() => {
            freigaben = false;
            onchanged();
        }}
    />
{/if}

<AntragDruck antrag={task} />
