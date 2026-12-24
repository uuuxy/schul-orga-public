<!-- StundenUebersicht.svelte – welche Stunden in welchem Jahrgang noch offen sind, über alle Klassen
     des Schuljahres und unabhängig vom Filter. Ein Haken heißt: alles verteilt. -->
<script lang="ts">
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { uiState } from "#lib/state/uiState.svelte.ts";
    import { jahrgaengeIn } from "./klassenfilter.svelte";
    import { stundenzellen, summen, type Summe } from "./offeneStunden";
    import { stundenText } from "./stundenText";
    import { jahrgangName } from "./zweige";

    let { onclose }: { onclose: () => void } = $props();

    const zellen = $derived(stundenzellen(matrixState.classes, matrixState.subjects, matrixState.stundenIn, (k, f) => matrixState.zuteilungenIn(k, f).length > 0));
    const jahrgaenge = $derived(jahrgaengeIn(zellen.map((z) => z.klasse)));
    const jeFachUndJahrgang = $derived(summen(zellen, (z) => `${z.fach.id}-${z.klasse.grade_level}`));
    const jeFach = $derived(summen(zellen, (z) => z.fach.id));
    const jeJahrgang = $derived(summen(zellen, (z) => z.klasse.grade_level));
    const gesamt = $derived(summen(zellen, () => "gesamt").gesamt);
    const faecher = $derived(matrixState.subjects.filter((f) => jeFach[f.id]).sort((a, b) => a.name.localeCompare(b.name, "de")));
</script>

{#snippet zelle(summe: Summe | undefined, fett = false)}
    <td class="px-2 py-2 text-right tabular-nums {fett ? 'font-medium text-on-surface' : 'text-on-surface-variant'}">
        {#if summe?.offen === 0}
            <Icon name="check" class="text-primary" /><span class="sr-only">alles verteilt</span>
        {:else if summe}
            {stundenText(summe.offen)}
        {/if}
    </td>
{/snippet}

<Dialog titel="Offene Stunden {uiState.schoolYear}" text="Stunden in der Woche, die noch niemand hat, je Fach und Jahrgang." {onclose} breit>
    <div class="max-h-[60vh] overflow-auto">
        <table class="w-full border-separate border-spacing-0 text-sm">
            <thead class="sticky top-0 bg-surface-container-high text-on-surface-variant [&_th]:border-b [&_th]:border-outline-variant">
                <tr>
                    <th scope="col" class="py-2 pr-2 text-left font-medium">Fach</th>
                    {#each jahrgaenge as jahrgang (jahrgang)}
                        <th scope="col" class="px-2 py-2 text-right font-medium" aria-label={jahrgangName(Number(jahrgang))}>{jahrgang}</th>
                    {/each}
                    <th scope="col" class="px-2 py-2 text-right font-medium">Alle</th>
                </tr>
            </thead>
            <tbody class="[&>tr:not(:last-child)>*]:border-b [&>tr>*]:border-outline-variant">
                {#each faecher as fach (fach.id)}
                    <tr>
                        <th scope="row" class="py-2 pr-2 text-left font-normal text-on-surface">{fach.name}</th>
                        {#each jahrgaenge as jahrgang (jahrgang)}{@render zelle(jeFachUndJahrgang[`${fach.id}-${jahrgang}`])}{/each}
                        {@render zelle(jeFach[fach.id], true)}
                    </tr>
                {/each}
            </tbody>
            <tfoot class="sticky bottom-0 bg-surface-container-high [&>tr>*]:border-t [&>tr>*]:border-outline-variant">
                <tr>
                    <th scope="row" class="py-2 pr-2 text-left font-medium text-on-surface">Alle Fächer</th>
                    {#each jahrgaenge as jahrgang (jahrgang)}{@render zelle(jeJahrgang[jahrgang], true)}{/each}
                    {@render zelle(gesamt, true)}
                </tr>
            </tfoot>
        </table>
    </div>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose}>Schließen</Button>
    {/snippet}
</Dialog>
