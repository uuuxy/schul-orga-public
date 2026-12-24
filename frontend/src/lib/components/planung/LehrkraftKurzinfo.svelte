<!-- LehrkraftKurzinfo.svelte – die Angaben einer Lehrkraft, solange die Maus auf ihrem Kürzel in der
     Matrix steht (M3 Rich tooltip). Ein Klick öffnet das Dossier mit denselben Angaben. -->
<script lang="ts">
    import type { LehrkraftImCockpit } from "#lib/state/matrixState.svelte.ts";
    import AngabenListe from "./AngabenListe.svelte";
    import { lehrkraftName } from "#lib/utils/lehrkraft.ts";

    let { lehrkraft, x, y }: { lehrkraft: LehrkraftImCockpit; x: number; y: number } = $props();
    const name = $derived(lehrkraftName(lehrkraft));
</script>

<div role="tooltip" class="pointer-events-none fixed z-50 max-w-80 rounded-xl bg-surface-container p-4 shadow-md" style="left: {x + 12}px; top: {y - 8}px;">
    <p class="mb-2 text-sm font-medium text-on-surface">{lehrkraft.kuerzel}{name && ` · ${name}`}</p>
    <AngabenListe angaben={lehrkraft} />
</div>
