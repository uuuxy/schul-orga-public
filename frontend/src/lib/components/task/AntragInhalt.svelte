<!-- AntragInhalt.svelte – was Beteiligte von einem Antrag lesen, unter seinem Kopf: Angaben, Anhänge
     und Verlauf. Dasselbe in „Meine Freigaben“, auf der Seite zum Link einer Stelle und auf der zum
     Status-Link der Lehrkraft (die liefert keinen Verlauf). Zugeklappt, wo nichts mehr zu tun ist. -->
<script lang="ts">
    import Angaben from "./Angaben.svelte";
    import AnhangListe from "./AnhangListe.svelte";
    import ApprovalTimeline from "./ApprovalTimeline.svelte";
    import Aufklapper from "#lib/components/ui/Aufklapper.svelte";
    import { buildTimeline } from "./verlauf";
    import type { AntragFuerBeteiligte, AntragOhneInternes } from "#lib/models/task.ts";

    let { antrag, zugeklappt = false }: { antrag: AntragOhneInternes & Partial<AntragFuerBeteiligte>; zugeklappt?: boolean } = $props();
</script>

{#snippet angaben()}
    <Angaben {antrag} />
    {#if antrag.attachments?.length}<AnhangListe anhaenge={antrag.attachments} />{/if}
{/snippet}

{#snippet verlauf()}
    <section aria-label="Verlauf">
        <ApprovalTimeline schritte={buildTimeline(antrag)} kompakt />
    </section>
{/snippet}

{#if zugeklappt}
    <div class="flex flex-wrap items-start gap-x-6 gap-y-4">
        <Aufklapper titel="Angaben">{@render angaben()}</Aufklapper>
        {#if antrag.verlauf?.length}<Aufklapper titel="Verlauf">{@render verlauf()}</Aufklapper>{/if}
    </div>
{:else}
    <div class="space-y-5">
        {@render angaben()}
        {#if antrag.verlauf?.length}{@render verlauf()}{/if}
    </div>
{/if}
