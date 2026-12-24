<!-- StellenBeteiligen.svelte – „Stellen beteiligen“: wer am Antrag beteiligt ist und wen die Schulleitung
     noch anfragen kann, Stellen und Zweigleitungen mit Person und Vertretung (Einstellungen →
     Abteilungen). Geht bis zur Entscheidung (Recht „beteiligen“); die Mails verschickt der Server. -->
<script lang="ts">
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import { taskService } from "#lib/api/taskService.ts";
    import { fehlertext } from "#lib/api/errors.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import { TaskStatus } from "#lib/types/domain.ts";
    import type { Stelle } from "#lib/models/api.gen.ts";
    import type { Task, TaskApproval } from "#lib/models/task.ts";

    interface Props {
        task: Task;
        onclose: () => void;
    }

    let { task, onclose }: Props = $props();

    const STAND: Partial<Record<TaskStatus, string>> = {
        [TaskStatus.PendingApproval]: "angefragt, Antwort steht aus",
        [TaskStatus.Approved]: "hat zugestimmt",
        [TaskStatus.Rejected]: "Einwand",
        [TaskStatus.Notified]: "bekommt ihn zur Kenntnis",
    };

    /** Wer schon geantwortet hat, braucht die Mail nicht mehr. */
    const nichtErreicht = (b: TaskApproval) => b.mail_abgelehnt === true && (b.status === TaskStatus.PendingApproval || b.status === TaskStatus.Notified);
    const stand = (b: TaskApproval) => (nichtErreicht(b) ? "E-Mail kam nicht an" : (STAND[b.status] ?? b.status));

    let stellen = $state<Stelle[]>([]);
    let beteiligt = $state<TaskApproval[]>([]);
    let laedt = $state(true);
    let fehler = $state<string | null>(null);
    let laeuft = $state(false);
    const weitere = $derived(stellen.filter((s) => !beteiligt.some((b) => b.role === s.rolle)));

    const adressen = (person?: string, vertretung?: string) => [person, vertretung ? `Vertretung ${vertretung}` : ""].filter(Boolean).join(" · ");

    async function laden(): Promise<void> {
        try {
            [stellen, beteiligt] = await Promise.all([taskService.stellen(), taskService.getApprovals(task.id)]);
            fehler = null;
        } catch (e) {
            fehler = fehlertext(e, "Die Stellen konnten nicht geladen werden.");
        } finally {
            laedt = false;
        }
    }
    // Auch wenn sich der Antrag ändert, während der Dialog offen ist: Eine Stelle hat geantwortet.
    $effect(() => void laden());

    async function ausfuehren(aktion: Promise<void>, erfolg: string, sonst: string): Promise<void> {
        laeuft = true;
        try {
            await aktion;
            toastState.addToast(erfolg, "success");
            await laden();
        } catch (e) {
            toastState.addToast(fehlertext(e, sonst), "error");
        } finally {
            laeuft = false;
        }
    }

    const anfragen = (s: Stelle) =>
        ausfuehren(taskService.requestApproval(task.id, s.id), `${s.rolle} ist beteiligt.`, "Die Stelle konnte nicht beteiligt werden.");

    async function entfernen(rolle: string): Promise<void> {
        const text = "Ihr Link gilt dann nicht mehr; Anfrage und Antwort bleiben im Verlauf.";
        if (!(await bestaetigen({ titel: `„${rolle}“ entfernen?`, text, bestaetigen: "Entfernen" }))) return;
        await ausfuehren(taskService.deleteApproval(task.id, rolle), `${rolle} ist nicht mehr beteiligt.`, "Die Stelle konnte nicht entfernt werden.");
    }
</script>

<Dialog titel="Stellen beteiligen" text="Beteiligte Stellen bekommen eine Mail mit einem Link zum Antrag." {onclose} breit>
    <div class="max-h-[60vh] space-y-6 overflow-y-auto">
        <Ladezustand {laedt} {fehler} onerneut={laden} />
        {#if beteiligt.length}
            <Liste titel="Beteiligt">
                {#each beteiligt as b (b.role)}
                    <ListenZeile titel={b.role} text="{stand(b)} · {adressen(b.email, b.vertretung)}" textFehler={nichtErreicht(b)}>
                        {#snippet hinten()}
                            <Button variant="text" onclick={() => entfernen(b.role)} disabled={laeuft} aria-label="{b.role} entfernen">Entfernen</Button>
                        {/snippet}
                    </ListenZeile>
                {/each}
            </Liste>
        {/if}
        {#if weitere.length}
            <Liste titel={beteiligt.length ? "Weitere Stellen" : "Stellen"}>
                {#each weitere as s (s.id)}
                    <ListenZeile
                        titel={s.rolle}
                        text={adressen(s.manager_email, s.vertretung_email) || "Noch keine Adresse (Einstellungen → Abteilungen)"}
                    >
                        {#snippet hinten()}
                            <Button
                                variant="text"
                                onclick={() => anfragen(s)}
                                disabled={laeuft || !s.manager_email}
                                aria-label="{s.rolle} {s.zur_kenntnis ? 'informieren' : 'anfragen'}">{s.zur_kenntnis ? "Informieren" : "Anfragen"}</Button
                            >
                        {/snippet}
                    </ListenZeile>
                {/each}
            </Liste>
        {/if}
    </div>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose}>Fertig</Button>
    {/snippet}
</Dialog>
