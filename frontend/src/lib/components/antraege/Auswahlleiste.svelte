<!-- Auswahlleiste.svelte – steht statt der Filter da, solange Anträge angekreuzt sind, wie in Gmail
     und Drive: wie viele es sind und was mit allen zugleich geht. Was nicht für jeden angekreuzten
     geht, ist grau. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { IconName } from "#lib/components/ui/iconNamen.ts";
    import EntscheidungsDialog from "./EntscheidungsDialog.svelte";
    import { antragsliste as liste } from "#lib/state/antragsliste.svelte.ts";
    import { fehlertext } from "#lib/api/errors.ts";
    import { taskService } from "#lib/api/taskService.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import { TaskStatus } from "#lib/types/domain.ts";
    import type { Sammelantwort } from "#lib/models/api.gen.ts";
    import type { Recht, Task } from "#lib/models/task.ts";

    let { ongeaendert }: { ongeaendert: () => void } = $props();

    let entscheidung = $state<"Approved" | "Rejected" | null>(null);
    let laeuft = $state(false);

    const anzahl = $derived(liste.ausgewaehlte.length);
    const alleDuerfen = (recht: Recht) => liste.ausgewaehlte.every((a) => a.darf?.includes(recht));
    const antraege = (n: number) => (n === 1 ? "1 Antrag" : `${n} Anträge`);

    /** Danach ist noch angekreuzt, was die Aktion nicht mitgenommen hat. */
    async function ausfuehren(aktion: (gewaehlt: Task[]) => Promise<Sammelantwort>, erfolg: string, sonst: string): Promise<void> {
        const gewaehlt = liste.ausgewaehlte;
        laeuft = true;
        try {
            const { anders } = await aktion(gewaehlt);
            entscheidung = null;
            liste.auswahl.clear();
            for (const id of anders) liste.auswahl.add(id);
            const fertig = gewaehlt.length - anders.length;
            const rest = anders.length ? `${antraege(anders.length)} nicht: Jemand anderes war schneller.` : "";
            toastState.addToast([fertig && `${antraege(fertig)} ${erfolg}${rest ? "," : ""}`, rest].filter(Boolean).join(" "), rest ? "warning" : "success");
        } catch (e) {
            toastState.addToast(fehlertext(e, sonst), "error");
        } finally {
            laeuft = false;
        }
        ongeaendert();
    }

    function entscheiden(begruendung: string): void {
        const status = entscheidung;
        if (!status) return;
        void ausfuehren(
            (gewaehlt) => taskService.updateStatusBulk(gewaehlt, status, begruendung || undefined),
            status === TaskStatus.Approved ? "genehmigt" : "abgelehnt",
            "Die Entscheidung konnte nicht gespeichert werden.",
        );
    }

    const archivieren = () =>
        ausfuehren((gewaehlt) => taskService.archiveBulk(gewaehlt.map((a) => a.id)), "archiviert", "Archivieren hat nicht geklappt.");
</script>

<!-- Am Handy nur das Symbol, ab mittlerer Breite mit Wort. -->
{#snippet aktion(name: string, icon: IconName, recht: Recht, warumNicht: string, onclick: () => void)}
    {const geht = $derived(alleDuerfen(recht))}
    <button type="button" class="btn-text max-sm:w-12 max-sm:px-0" aria-label={name} title={geht ? name : warumNicht} disabled={!geht || laeuft} {onclick}>
        <Icon name={icon} />
        <span class="max-sm:hidden">{name}</span>
    </button>
{/snippet}

<div class="flex min-h-12 min-w-0 flex-1 items-center gap-1 rounded-full bg-secondary-container pr-2 pl-1 text-on-secondary-container" role="toolbar" aria-label="Ausgewählte Anträge">
    <button type="button" class="btn-icon" aria-label="Auswahl aufheben" title="Auswahl aufheben" onclick={() => liste.auswahl.clear()}>
        <Icon name="close" groesse={24} />
    </button>
    <span class="mr-auto text-sm font-medium whitespace-nowrap" aria-live="polite">{anzahl} ausgewählt</span>
    {@render aktion("Genehmigen", "check", "entscheiden", "Zurückgezogene Anträge lassen sich nicht entscheiden", () => (entscheidung = TaskStatus.Approved))}
    {@render aktion("Ablehnen", "block", "entscheiden", "Zurückgezogene Anträge lassen sich nicht entscheiden", () => (entscheidung = TaskStatus.Rejected))}
    {@render aktion("Archivieren", "archive", "archivieren", "Archivieren lassen sich nur entschiedene Anträge", archivieren)}
</div>

{#if entscheidung}
    <EntscheidungsDialog status={entscheidung} antraege={liste.ausgewaehlte} {laeuft} onentscheiden={entscheiden} onclose={() => (entscheidung = null)} />
{/if}
