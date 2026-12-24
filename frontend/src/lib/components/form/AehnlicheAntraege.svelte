<!-- AehnlicheAntraege.svelte – Hinweis über dem Abschicken: Die Klasse hat an dem Tag oder in der
     Woche schon etwas vor. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import { STATUS_LABELS, type AntragOhneInternes } from "#lib/models/task.ts";
    import { formatDateDE, getTaskDateISO, weekdayShort } from "#lib/utils/taskDate.ts";

    let { antraege }: { antraege: AntragOhneInternes[] } = $props();

    const wann = (a: AntragOhneInternes): string => {
        const tag = getTaskDateISO(a);
        return tag ? `${weekdayShort(tag)}, ${formatDateDE(tag)}` : "";
    };
</script>

<div role="status" class="no-print">
    {#if antraege.length}
        <div class="flex gap-3 rounded-2xl bg-warning-container p-4 text-sm text-on-warning-container">
            <Icon name="info" groesse={24} />
            <div class="min-w-0">
                <p class="font-semibold">Diese Klasse hat schon etwas vor</p>
                <ul class="mt-1 space-y-1">
                    {#each antraege as antrag (antrag.id)}
                        <li class="wrap-anywhere">{wann(antrag)}: {antrag.title} ({STATUS_LABELS[antrag.status]})</li>
                    {/each}
                </ul>
                <p class="mt-2">Abschicken können Sie trotzdem.</p>
            </div>
        </div>
    {/if}
</div>
