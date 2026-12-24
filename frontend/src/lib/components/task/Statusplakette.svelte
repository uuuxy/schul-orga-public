<!-- Statusplakette.svelte – der Stand eines Antrags, überall mit demselben Wort, Symbol und derselben
     Farbe: Liste und Detail der Schulleitung, Karten der Beteiligten, Seiten hinter den Links. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { IconName } from "#lib/components/ui/iconNamen.ts";
    import { STATUS_LABELS } from "#lib/models/task.ts";
    import { TaskStatus } from "#lib/types/domain.ts";

    let { status }: { status: TaskStatus } = $props();

    const RUHIG = "bg-surface-container-highest text-on-surface-variant";
    const STIL: Partial<Record<TaskStatus, { icon: IconName; farbe: string; titel: string }>> = {
        [TaskStatus.Open]: { icon: "inbox", farbe: RUHIG, titel: "Liegt der Schulleitung zur Entscheidung vor." },
        [TaskStatus.PendingApproval]: {
            icon: "hourglass_top",
            farbe: "bg-warning-container text-on-warning-container",
            titel: "Wartet auf die Antwort der beteiligten Stellen.",
        },
        [TaskStatus.Approved]: { icon: "check_circle", farbe: "bg-success-container text-on-success-container", titel: "Der Antrag ist genehmigt." },
        [TaskStatus.Rejected]: { icon: "cancel", farbe: "bg-error-container text-on-error-container", titel: "Der Antrag ist abgelehnt." },
        [TaskStatus.Withdrawn]: { icon: "undo", farbe: RUHIG, titel: "Die Lehrkraft hat den Antrag zurückgezogen." },
    };
    const stil = $derived(STIL[status]);
</script>

{#if stil}
<span class="inline-flex shrink-0 items-center gap-1 rounded-full px-2.5 py-1 text-xs font-semibold whitespace-nowrap {stil.farbe}" title={stil.titel}>
    <Icon name={stil.icon} groesse={18} />
    {STATUS_LABELS[status]}
</span>
{/if}
