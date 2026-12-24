<!--
    ListenZeile.svelte – eine Zeile einer Liste nach Material 3 (List item): vorne ein Symbol,
    Avatar oder Farbpunkt, in der Mitte Titel (body-large) und Text (body-medium), hinten eine
    Aktion. Mit href ist die ganze Zeile ein Link, mit onclick ein Knopf; „hinten“ ist dann nur
    Zierde wie ein Pfeil. Ohne beides trägt „hinten“ das Bedienelement selbst, etwa das Menü der
    Rolle. Adressen und lange Wörter brechen um, statt abgeschnitten zu werden (Umbrechbar).
    Gehört in Liste.
-->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Umbrechbar from "./Umbrechbar.svelte";

    interface Props {
        titel: string;
        text?: string;
        /** Der Text in Fehlerfarbe, etwa „Keine Adresse“. */
        textFehler?: boolean;
        href?: string;
        onclick?: () => void;
        /** Name für Screenreader, wenn die Zeile Knopf oder Link ist, etwa „Hausmeister bearbeiten“. */
        label?: string;
        vorne?: Snippet;
        hinten?: Snippet;
    }

    let { titel, text, textFehler = false, href, onclick, label, vorne, hinten }: Props = $props();
    // rounded-[inherit]: Hover-Fläche und Fokusring folgen den runden Ecken der ersten und letzten Zeile.
    const zeile = "flex min-h-14 w-full items-center gap-4 rounded-[inherit] px-4 py-2 text-left -outline-offset-2";
</script>

{#snippet inhalt()}
    {@render vorne?.()}
    <span class="min-w-0 flex-1">
        <span class="block text-base text-on-surface"><Umbrechbar text={titel} /></span>
        {#if text}
            <span class="block text-sm {textFehler ? 'text-error' : 'text-on-surface-variant'}"><Umbrechbar {text} /></span>
        {/if}
    </span>
    {@render hinten?.()}
{/snippet}

<li class="first:rounded-t-[11px] last:rounded-b-[11px]">
    {#if href}
        <a {href} aria-label={label} class="m3-state {zeile} no-underline">{@render inhalt()}</a>
    {:else if onclick}
        <button type="button" {onclick} aria-label={label} class={zeile}>{@render inhalt()}</button>
    {:else}
        <div class={zeile}>{@render inhalt()}</div>
    {/if}
</li>
