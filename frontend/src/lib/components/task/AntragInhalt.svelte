<!-- AntragInhalt.svelte – was Beteiligte von einem Antrag lesen, unter seinem Kopf: Angaben, Anhänge
     und Verlauf. Dasselbe in „Meine Freigaben“, auf der Seite zum Link einer Stelle und auf der zum
     Status-Link der Lehrkraft (die liefert keinen Verlauf). -->
<script lang="ts">
    import Angaben from "./Angaben.svelte";
    import AnhangListe from "./AnhangListe.svelte";
    import ApprovalTimeline from "./ApprovalTimeline.svelte";
    import { buildTimeline } from "./verlauf";
    import type { AntragFuerBeteiligte, AntragOhneInternes } from "#lib/models/task.ts";

    let { antrag }: { antrag: AntragOhneInternes & Partial<AntragFuerBeteiligte> } = $props();
</script>

<div class="space-y-5">
    <Angaben {antrag} />
    {#if antrag.attachments?.length}<AnhangListe anhaenge={antrag.attachments} />{/if}
    {#if antrag.verlauf?.length}
        <section aria-label="Verlauf">
            <ApprovalTimeline schritte={buildTimeline(antrag)} kompakt />
        </section>
    {/if}
</div>
