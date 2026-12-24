<!-- SchrittAbsenden.svelte – Alles auf einen Blick, dann absenden. Danach steht dort „abgegeben am …“;
     bis zum Ende der Abfrage lässt sich alles ändern und erneut absenden. -->
<script lang="ts">
    import Button from "#lib/components/ui/Button.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { stundenText } from "../stundenText";
    import Stufenbilanz from "./Stufenbilanz.svelte";
    import { datumText, klassenleitungText, zeitText } from "./anzeige";
    import type { Einsatzwuensche } from "./useEinsatzwuensche.svelte";

    let { ew }: { ew: Einsatzwuensche } = $props();

    const anzahlWuensche = $derived(matrixState.wuensche.filter((w) => w.user_kuerzel === authState.kuerzel).length);
    const faecher = $derived(matrixState.meineFaecher.map((f) => f.name).join(", ") || "–");
</script>

<dl class="grid max-w-xl grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-sm">
    <dt class="text-on-surface-variant">Soll</dt>
    <dd class="text-on-surface">{stundenText(ew.soll)} Std. (Deputat {stundenText(ew.stunden.deputat)}, Reduzierung {stundenText(ew.stunden.reduzierung)})</dd>
    <dt class="text-on-surface-variant">Fächer</dt>
    <dd class="text-on-surface">{faecher}</dd>
    <dt class="text-on-surface-variant">Wünsche</dt>
    <dd class="text-on-surface">{anzahlWuensche}</dd>
    <dt class="text-on-surface-variant">Klassenleitung</dt>
    <dd class="text-on-surface">{klassenleitungText(ew.sonstiges.klassenleitung)}</dd>
</dl>

<div class="mt-4 max-w-3xl"><Stufenbilanz {ew} /></div>

{#if ew.abgegebenAm}
    <p role="status" class="mt-6 max-w-prose rounded-xl bg-primary-container px-4 py-3 text-sm text-on-primary-container">
        Abgegeben am {zeitText(ew.abgegebenAm)}.
        {#if !ew.readOnly}Bis zum Ende der Abfrage{ew.frist ? ` am ${datumText(ew.frist)}` : ""} können Sie alles ändern und erneut absenden.{/if}
    </p>
{/if}

{#if !ew.readOnly}
    <Button class="mt-6" disabled={ew.sendet} onclick={ew.absenden}>
        {ew.abgegebenAm ? "Erneut absenden" : "Absenden"}
    </Button>
{/if}
