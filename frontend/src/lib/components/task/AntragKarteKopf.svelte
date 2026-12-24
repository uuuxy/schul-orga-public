<!-- AntragKarteKopf.svelte – Kopf eines Antrags für Beteiligte („Meine Anträge“, „Meine
     Freigaben“, die Seiten hinter den Links): Termin, Titel, Art · Klasse · Datum · Lehrkraft und
     der Stand, am Handy unter dem Titel statt daneben. -->
<script lang="ts">
    import { authState } from "#lib/state/authState.svelte.ts";
    import { klassenText } from "#lib/utils/klassen.ts";
    import type { AntragFuerBeteiligte } from "#lib/models/task.ts";
    import { formatDateDE, getTaskDateISO } from "#lib/utils/taskDate.ts";
    import Statusplakette from "./Statusplakette.svelte";
    import Terminmarke from "./Terminmarke.svelte";

    interface Props {
        antrag: Pick<AntragFuerBeteiligte, "title" | "category" | "class" | "status" | "due_date"> & { teacher_code?: string };
        /** Überschrift der Seite (1) oder einer Karte unter einer Zwischenüberschrift (3). */
        ebene?: 1 | 3;
    }

    let { antrag, ebene = 3 }: Props = $props();

    const termin = $derived(getTaskDateISO(antrag));
    /** Beim eigenen Antrag sagt das Kürzel nichts Neues; ohne eines steht dort der Name aus der Adresse. */
    const ich = $derived(authState.kuerzel || authState.email.split("@")[0]);
    const kuerzel = $derived(antrag.teacher_code === ich ? "" : antrag.teacher_code);
    const unterzeile = $derived(
        [antrag.category, klassenText(antrag.class), termin && formatDateDE(termin), kuerzel].filter(Boolean).join(" · "),
    );
</script>

<div class="flex items-start gap-3">
    <Terminmarke {termin} />
    <div class="flex min-w-0 flex-1 flex-wrap items-start justify-between gap-x-3 gap-y-2">
        <div class="min-w-0 max-sm:w-full sm:flex-1">
            <svelte:element this={`h${ebene}`} class="font-semibold text-on-surface wrap-break-word {ebene === 1 ? 'text-xl' : 'text-base'}">{antrag.title}</svelte:element>
            <p class="text-sm text-on-surface-variant">{unterzeile}</p>
        </div>
        <Statusplakette status={antrag.status} />
    </div>
</div>
