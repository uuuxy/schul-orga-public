<!-- SchrittWeiterfuehren.svelte – Die eigenen Fächer und die Klassen aus dem Vorjahr, die die
     Lehrkraft weiterführen möchte. Eingeschaltet heißt: „Sehr gern“ in der Folgeklasse. -->
<script lang="ts">
    import M3Switch from "#lib/components/ui/M3Switch.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import FaecherAuswahl from "./FaecherAuswahl.svelte";
    import type { Folgeklasse } from "#lib/models/api.gen.ts";
    import type { Einsatzwuensche } from "./useEinsatzwuensche.svelte";

    let { ew }: { ew: Einsatzwuensche } = $props();

    const meinWunsch = (f: Folgeklasse) =>
        matrixState.wuensche.find((w) => w.class_id === f.klasse_id && w.subject_id === f.fach_id && w.user_kuerzel === authState.kuerzel);

    async function umschalten(f: Folgeklasse, an: boolean) {
        const wunsch = meinWunsch(f);
        if (an && !wunsch) await matrixState.wuenschen(f.klasse_id, f.fach_id, 1);
        if (!an && wunsch) await matrixState.loescheWunsch(wunsch.id);
    }
</script>

<h3 class="mb-1 text-base font-medium text-on-surface">Ihre Fächer</h3>
<p class="mb-3 max-w-prose text-sm text-on-surface-variant">Die Matrix im nächsten Schritt zeigt diese Fächer.</p>
<FaecherAuswahl disabled={ew.readOnly} />

<h3 class="mb-1 mt-8 text-base font-medium text-on-surface">Klassen weiterführen</h3>
{#if ew.folgeklassen.length === 0}
    <p class="max-w-prose text-sm text-on-surface-variant">
        Aus dem letzten Schuljahr ist keine Zuteilung veröffentlicht. Klassen, die Sie weiterführen möchten,
        tragen Sie im nächsten Schritt mit „Sehr gern“ ein.
    </p>
{:else}
    <p class="mb-3 max-w-prose text-sm text-on-surface-variant">Eingeschaltet heißt: „Sehr gern“ in der Folgeklasse.</p>
    <ul class="max-w-xl divide-y divide-outline-variant rounded-xl border border-outline-variant">
        {#each ew.folgeklassen as f (`${f.klasse_id}-${f.fach_id}`)}
            <li class="px-4 py-3">
                <M3Switch id={`weiter-${f.klasse_id}-${f.fach_id}`} checked={!!meinWunsch(f)} disabled={ew.readOnly} onchange={(e: Event) => umschalten(f, (e.currentTarget as HTMLInputElement).checked)}>
                    {f.fach}: {f.klasse_alt} → <strong>{f.klasse}</strong>
                </M3Switch>
            </li>
        {/each}
    </ul>
{/if}
