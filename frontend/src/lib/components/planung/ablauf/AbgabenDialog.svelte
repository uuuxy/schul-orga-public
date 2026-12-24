<!-- AbgabenDialog.svelte – wer seine Einsatzwünsche abgegeben hat und wann, und wer noch fehlt. -->
<script lang="ts">
    import type { Ablauf, LehrkraftMitAngaben } from "#lib/models/api.gen.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import { formatDate } from "#lib/utils/date.ts";
    import { lehrkraftName } from "#lib/utils/lehrkraft.ts";
    import { hatAbgegeben } from "./ablaufTexte";

    let { stand, onclose }: { stand: Ablauf; onclose: () => void } = $props();

    const fehlen = $derived(stand.lehrkraefte.filter((l) => !hatAbgegeben(l)));
    const abgegeben = $derived(stand.lehrkraefte.filter(hatAbgegeben));
</script>

{#snippet gruppe(titel: string, lehrkraefte: LehrkraftMitAngaben[])}
    {#if lehrkraefte.length}
        <section aria-label={titel} class="text-sm">
            <h3 class="font-medium text-on-surface">{titel} <span class="font-normal text-on-surface-variant">({lehrkraefte.length})</span></h3>
            <ul class="mt-1 text-on-surface-variant">
                {#each lehrkraefte as l (l.id)}
                    <li class="wrap-anywhere">
                        <span class="font-medium text-on-surface">{l.kuerzel}</span>
                        {[lehrkraftName(l), l.abgegeben_am ? `am ${formatDate(l.abgegeben_am)}` : !l.email && "ohne E-Mail-Adresse"].filter(Boolean).join(", ")}
                    </li>
                {/each}
            </ul>
        </section>
    {/if}
{/snippet}

<Dialog titel="Abgaben {stand.school_year}" {onclose} breit>
    {@render gruppe("Fehlen noch", fehlen)}
    {@render gruppe("Abgegeben", abgegeben)}
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose}>Schließen</Button>
    {/snippet}
</Dialog>
