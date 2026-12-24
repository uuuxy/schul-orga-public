<!--
    Dialog.svelte – der M3-Dialog: Überschrift, erklärender Text, eigener Inhalt, Aktionen.

    Gestalt nach Material 3: Fläche surface-container-high, Rundung 28 px, Innenabstand 24 px,
    Überschrift headline-small, Text body-medium, Aktionen als Textknöpfe rechts mit dem Verb
    ganz außen („Abbrechen“ · „Löschen“). Breite nach Inhalt zwischen 280 und 560 px; „breit“
    nimmt die vollen 560 px, für Fenster mit Eingabefeldern. Grundlage ist ModalWrapper.

    Für eine Ja/Nein-Frage gibt es bestaetigen() aus #lib/state/bestaetigenState.svelte.ts.
-->
<script lang="ts">
    import type { Snippet } from "svelte";
    import ModalWrapper from "./ModalWrapper.svelte";

    interface Props {
        titel: string;
        /** Erklärt, was passiert. Eine Frage gehört in den Titel, nicht hierher. */
        text?: string;
        onclose: () => void;
        children?: Snippet;
        aktionen: Snippet;
        breit?: boolean;
    }

    let { titel, text, onclose, children, aktionen, breit = false }: Props = $props();
    const id = $props.id();
</script>

<ModalWrapper
    {onclose}
    labelledby={id}
    class="min-w-[280px] max-w-[min(560px,calc(100%_-_2rem))] rounded-3xl bg-surface-container-high p-6 shadow-elevation-3 {breit ? 'w-full' : ''}"
>
    <div class="flex flex-col gap-4">
        <h2 {id} class="text-xl text-on-surface">{titel}</h2>
        {#if text}
            <p class="text-sm text-on-surface-variant">{text}</p>
        {/if}
        {@render children?.()}
        <div class="flex flex-wrap justify-end gap-2 pt-2">
            {@render aktionen()}
        </div>
    </div>
</ModalWrapper>
