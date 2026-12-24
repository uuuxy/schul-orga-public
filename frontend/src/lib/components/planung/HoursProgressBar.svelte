<!-- HoursProgressBar.svelte – Zugeteilte Stunden gegen das Soll, als M3-Fortschrittsbalken.
     Ohne Soll (kein Deputat angegeben) steht das dabei, statt eine Zahl anzunehmen. -->
<script lang="ts">
    import { stundenText } from "./stundenText";

    let { targetHours, assignedHours }: { targetHours: number | null; assignedHours: number } = $props();

    function hinweisText(soll: number | null, ist: number): string {
        if (soll === null) return "Deputat nicht angegeben";
        if (ist > soll) return `${stundenText(ist - soll)} Std. zu viel`;
        if (ist === soll) return "Soll erreicht";
        return `${stundenText(soll - ist)} Std. offen`;
    }

    const ueber = $derived(targetHours !== null && assignedHours > targetHours);
    const anteil = $derived(targetHours ? Math.min(assignedHours / targetHours, 1) * 100 : 0);
</script>

<div class="w-full">
    <div class="mb-1 flex items-center justify-between text-label-small">
        <span class="font-medium text-on-surface-variant">{stundenText(assignedHours)} / {stundenText(targetHours)} Std.</span>
        <span class="font-semibold {ueber ? 'text-error' : 'text-on-surface-variant'}">{hinweisText(targetHours, assignedHours)}</span>
    </div>
    <div class="h-1 w-full overflow-hidden rounded-full bg-surface-container-highest" role="progressbar" aria-label="Zugeteilte Stunden"
        aria-valuemin={0} aria-valuemax={targetHours ?? 0} aria-valuenow={assignedHours}>
        <div class="h-full rounded-full transition-[width] duration-150 {ueber ? 'bg-error' : 'bg-primary'}" style="width: {anteil}%"></div>
    </div>
</div>
