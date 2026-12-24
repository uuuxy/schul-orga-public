<!-- Zahlentabelle.svelte – je Fach eine Zeile mit Zahlen (Zahlenzelle), zum Durchtippen wie in Google
     Sheets: Eingabe- und Pfeiltasten wechseln das Feld. Kopf und Summen bleiben beim Rollen stehen. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import { zellenpfeil } from "../zellenfokus";

    interface Props {
        spalten: string[];
        /** Unter jeder Spalte, null lässt sie leer. Ohne Summen fehlt die Zeile. */
        summen?: (number | null)[];
        children: Snippet;
    }

    let { spalten, summen, children }: Props = $props();
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="max-h-[55vh] overflow-y-auto" onkeydown={(e) => zellenpfeil(e, e.key === "Enter" ? "ArrowDown" : e.key)}>
    <table class="w-full border-separate border-spacing-0 text-sm">
        <thead class="sticky top-0 z-10 bg-surface-container-high text-on-surface-variant [&_th]:border-b [&_th]:border-outline-variant [&_th]:py-2 [&_th]:align-bottom [&_th]:font-medium">
            <tr>
                <th scope="col" class="w-full text-left">Fach</th>
                {#each spalten as spalte (spalte)}<th scope="col">{spalte}</th>{/each}
            </tr>
        </thead>
        <tbody>{@render children()}</tbody>
        {#if summen}
            <tfoot class="sticky bottom-0 bg-surface-container-high font-medium tabular-nums text-on-surface [&>tr>*]:border-t [&>tr>*]:border-outline-variant [&>tr>*]:py-2">
                <tr>
                    <th scope="row" class="text-left font-medium">Zusammen</th>
                    {#each summen as summe, i (i)}<td class="text-center">{summe}</td>{/each}
                </tr>
            </tfoot>
        {/if}
    </table>
</div>
