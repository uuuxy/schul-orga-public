<!-- LehrkraftDossier.svelte – alles zu einer Lehrkraft am rechten Rand des Cockpits (M3 Side sheet):
     Stunden, Fächer, Wünsche und ihre übrigen Angaben. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import AngabenListe from "./AngabenListe.svelte";
    import HoursProgressBar from "./HoursProgressBar.svelte";
    import { lehrkraftName } from "#lib/utils/lehrkraft.ts";
    import { prioritaetWort } from "./prioritaet";

    let { kuerzel, isOpen, onclose }: { kuerzel: string; isOpen: boolean; onclose: () => void } = $props();

    const lehrkraft = $derived(matrixState.lehrkraft(kuerzel));
    const wer = $derived(lehrkraft ? [lehrkraftName(lehrkraft), lehrkraft.email].filter(Boolean).join(" · ") : "");
    const faecher = $derived(lehrkraft?.faecher ?? []);

    const wuensche = $derived(matrixState.wuensche.filter((w) => w.user_kuerzel === kuerzel));
    const jeStufe = $derived([1, 2, 3].map((stufe) => ({ stufe, anzahl: wuensche.filter((w) => w.priority === stufe).length })));
    const umkaempft = $derived(
        wuensche.filter((w) => matrixState.wuensche.some((o) => o.class_id === w.class_id && o.subject_id === w.subject_id && o.user_kuerzel !== kuerzel)).length
    );
</script>

{#snippet abschnitt(titel: string)}
    <h3 class="mb-2 text-sm font-medium text-on-surface">{titel}</h3>
{/snippet}

<!-- inert: Zugeschoben steht das Blatt neben dem Bild, die Tab-Taste darf nicht hinein. -->
<aside
    aria-label="Dossier {kuerzel}"
    inert={!isOpen}
    class="fixed right-0 top-0 z-40 flex h-full w-80 flex-col rounded-l-2xl bg-surface-container-low shadow-lg transition-[translate,visibility] duration-300 ease-out
        {isOpen ? 'translate-x-0' : 'invisible translate-x-full'}"
>
    <div class="flex shrink-0 items-start justify-between gap-2 py-3 pl-6 pr-3">
        <div class="min-w-0 pt-2">
            <h2 class="text-lg text-on-surface">{kuerzel}</h2>
            <p class="text-xs text-on-surface-variant wrap-break-word">{wer}</p>
        </div>
        <button type="button" class="btn-icon" onclick={onclose} aria-label="Dossier schließen"><Icon name="close" groesse={24} /></button>
    </div>

    <div class="flex-1 space-y-6 overflow-y-auto px-6 pb-6">
        <section>
            {@render abschnitt("Stunden")}
            <HoursProgressBar targetHours={lehrkraft?.soll ?? null} assignedHours={lehrkraft?.zugeteilt ?? 0} />
        </section>
        <section>
            {@render abschnitt("Fächer")}
            <p class="text-sm {faecher.length ? 'text-on-surface' : 'text-on-surface-variant'}">{faecher.join(", ") || "Keine eingetragen"}</p>
        </section>
        <section>
            {@render abschnitt("Wünsche")}
            {#if wuensche.length > 0}
                <dl class="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-sm text-on-surface">
                    {#each jeStufe as { stufe, anzahl } (stufe)}
                        <dt class="text-on-surface-variant">{prioritaetWort(stufe)}</dt>
                        <dd class="tabular-nums">{anzahl}</dd>
                    {/each}
                </dl>
                {#if umkaempft > 0}
                    <p class="mt-2 text-sm text-on-surface-variant">{umkaempft === 1 ? "Einen" : umkaempft} davon wünschen sich auch andere.</p>
                {/if}
            {:else}
                <p class="text-sm text-on-surface-variant">Keine Wünsche eingetragen</p>
            {/if}
        </section>
        <section>
            {@render abschnitt("Angaben")}
            <AngabenListe angaben={lehrkraft} />
        </section>
    </div>
</aside>
