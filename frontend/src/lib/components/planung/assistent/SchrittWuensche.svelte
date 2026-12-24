<!-- SchrittWuensche.svelte – Neue Wünsche in der Matrix; darüber die Stunden je Stufe gegen das Soll. -->
<script lang="ts">
    import WishMatrix from "../WishMatrix.svelte";
    import M3FilterChip from "#lib/components/ui/M3FilterChip.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { ALLE, Klassenfilter } from "../klassenfilter.svelte";
    import KlassenfilterChips from "../KlassenfilterChips.svelte";
    import Stufenbilanz from "./Stufenbilanz.svelte";
    import type { Einsatzwuensche } from "./useEinsatzwuensche.svelte";

    let { ew }: { ew: Einsatzwuensche } = $props();

    // Zweig und Jahrgang teilt der Assistent mit der Matrix; er zeigt anfangs alle Jahrgänge.
    const filter = new Klassenfilter(ALLE);
    let nurMeineFaecher = $state(matrixState.meineFaecher.length > 0);
</script>

<p class="mb-4 max-w-prose text-sm text-on-surface-variant">
    Wählen Sie eine Zelle und dann, wie gern Sie das Fach dort unterrichten würden. Das Kollegium sieht Ihr
    Kürzel und die Stufe; jeder Wunsch ist sofort gespeichert.
</p>
<Stufenbilanz {ew} />

<div class="my-4 flex flex-wrap items-center gap-x-2 gap-y-4">
    <KlassenfilterChips {filter} />
    <M3FilterChip label="Nur meine Fächer" bind:selected={nurMeineFaecher} />
</div>

<div class="h-[70vh] min-h-96 overflow-hidden rounded-xl border border-outline-variant">
    <WishMatrix ansicht="eigene" readOnly={ew.readOnly} klassenfilter={filter} {nurMeineFaecher} />
</div>
