<!-- Monatsraster.svelte – ein Monat als Tabelle, wie im Google Kalender: Genehmigtes ist in der
     Farbe der Antragsart getönt (so ist die Schrift auf jeder Farbe lesbar), noch nicht
     Entschiedenes nur umrandet. Jeder Termin führt zu seinem Antrag; was in einem Tag keinen Platz
     hat, steht hinter „+2 weitere“. -->
<script lang="ts">
    import type { Termin } from "#lib/api/termine.ts";
    import { kategorien } from "#lib/state/kategorien.svelte.ts";
    import { WOCHENTAGE, monatsname, wochen, type Tag } from "./monat";
    import { antragsLink, istOffen, terminTag, terminText } from "./terminliste";

    interface Props {
        monat: string;
        termine: Termin[];
        onmehr: (tag: string) => void;
    }

    let { monat, termine, onmehr }: Props = $props();

    const PLATZ = 3;
    const vonTag = (tag: Tag) => termine.filter((t) => terminTag(t) === tag.iso);
</script>

{#snippet eintrag(termin: Termin)}
    {const farbe = $derived(kategorien.farbe(termin.category))}
    <a
        href={antragsLink(termin)}
        title="{termin.title} · {terminText(termin)}"
        class="m3-state block truncate rounded-md border-2 px-1.5 text-xs leading-5 font-medium text-on-surface no-underline -outline-offset-1"
        style:border-color={istOffen(termin) ? farbe : "transparent"}
        style:border-left-color={farbe}
        style:background-color={istOffen(termin) ? undefined : `color-mix(in srgb, ${farbe} 30%, var(--color-surface))`}
    >
        {termin.title}{#if istOffen(termin)}<span class="sr-only">, noch nicht entschieden</span>{/if}
    </a>
{/snippet}

<div class="overflow-hidden rounded-2xl border border-outline-variant/60">
    <table class="w-full table-fixed border-collapse">
        <caption class="sr-only">{monatsname(monat)}</caption>
        <thead>
            <tr>
                {#each WOCHENTAGE as wochentag (wochentag)}
                    <th scope="col" class="py-2 text-xs font-medium text-on-surface-variant">{wochentag}</th>
                {/each}
            </tr>
        </thead>
        <tbody>
            {#each wochen(monat) as woche (woche[0].iso)}
                <tr>
                    {#each woche as tag (tag.iso)}
                        {const eigene = $derived(vonTag(tag))}
                        {const sichtbar = $derived(eigene.length > PLATZ ? eigene.slice(0, PLATZ - 1) : eigene)}
                        <td class="h-28 border-t border-l border-outline-variant/40 p-1 align-top first:border-l-0 {tag.imMonat ? '' : 'bg-surface-container-low'}">
                            <span
                                class="mx-auto flex h-6 w-6 items-center justify-center rounded-full text-xs
                                    {tag.heute ? 'bg-primary font-medium text-on-primary' : tag.imMonat ? 'text-on-surface' : 'text-on-surface-variant'}"
                                aria-current={tag.heute ? "date" : undefined}>{tag.tag}</span
                            >
                            <ul class="mt-1 space-y-0.5">
                                {#each sichtbar as termin (termin.id)}<li>{@render eintrag(termin)}</li>{/each}
                                {#if eigene.length > sichtbar.length}
                                    <li>
                                        <button type="button" class="w-full rounded-md px-1.5 text-left text-xs leading-6 font-medium text-on-surface-variant -outline-offset-1" onclick={() => onmehr(tag.iso)}>
                                            +{eigene.length - sichtbar.length} weitere
                                        </button>
                                    </li>
                                {/if}
                            </ul>
                        </td>
                    {/each}
                </tr>
            {/each}
        </tbody>
    </table>
</div>
