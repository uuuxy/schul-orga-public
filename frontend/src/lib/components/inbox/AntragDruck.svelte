<!-- AntragDruck.svelte – der offene Antrag auf Papier: Kopf, Angaben, Verlauf und die beiden
     Unterschriften. Am Bildschirm unsichtbar; die Seite hängt direkt am <body>, damit beim Drucken
     alles andere wegfallen kann (styles „.druckseite“ in app.css), auch die Listen mit eigenem
     Bildlauf, die sonst nach einer Bildschirmhöhe abbrächen. -->
<script lang="ts">
    import PrintSignatures from "#lib/components/form/PrintSignatures.svelte";
    import Angaben from "#lib/components/task/Angaben.svelte";
    import ApprovalTimeline from "#lib/components/task/ApprovalTimeline.svelte";
    import { buildTimeline } from "#lib/components/task/verlauf.ts";
    import { STATUS_LABELS, type Task } from "#lib/models/task.ts";
    import { formatDate } from "#lib/utils/date.ts";
    import { klassenText } from "#lib/utils/klassen.ts";
    import { formatDateDE, getTaskDateISO, weekdayShort } from "#lib/utils/taskDate.ts";

    let { antrag }: { antrag: Task } = $props();

    const termin = $derived(getTaskDateISO(antrag));
    const kopf = $derived([
        ["Termin", termin ? `${weekdayShort(termin)}, ${formatDateDE(termin)}` : "ohne Termin"],
        ["Klasse / Kurs", klassenText(antrag.class) || "–"],
        ["Lehrkraft", [antrag.teacher_code, antrag.requestor_email].filter(Boolean).join(" · ")],
        ["Eingegangen", formatDate(antrag.created_at)],
    ]);

    function anDenBody(seite: HTMLElement) {
        document.body.append(seite);
        return () => seite.remove();
    }
</script>

<div class="druckseite hidden space-y-6 print:block" {@attach anDenBody}>
    <div>
        <p class="text-sm">{antrag.category} · {STATUS_LABELS[antrag.status]}</p>
        <h1 class="mt-1 text-2xl">{antrag.title}</h1>
    </div>
    <dl class="grid grid-cols-2 gap-x-6 gap-y-4 border-y border-outline-variant py-4">
        {#each kopf as [label, wert] (label)}
            <div>
                <dt class="text-xs">{label}</dt>
                <dd class="mt-0.5 text-sm wrap-anywhere">{wert}</dd>
            </div>
        {/each}
    </dl>
    <Angaben {antrag} />
    <div class="break-inside-avoid">
        <h2 class="mb-3 text-sm font-semibold">Verlauf</h2>
        <ApprovalTimeline schritte={buildTimeline(antrag)} kompakt />
    </div>
    <PrintSignatures />
</div>
