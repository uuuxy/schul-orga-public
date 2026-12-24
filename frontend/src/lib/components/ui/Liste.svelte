<!--
    Liste.svelte – ein Abschnitt als Liste, wie in den Einstellungen der Google-Apps: Überschrift
    (mit Anzahl), ein Satz dazu, daneben eine Aktion wie „Hinzufügen“, darunter die Zeilen in
    einem Rahmen mit Trennlinien, ohne Karte darum. Die Zeilen bringt der Aufrufer mit, meist als
    ListenZeile.
-->
<script lang="ts">
    import type { Snippet } from "svelte";

    interface Props {
        titel: string;
        /** Nur für Screenreader, wenn die Seite schon so heißt. */
        titelVersteckt?: boolean;
        anzahl?: number;
        hinweis?: string;
        /** Steht in einer eigenen Zeile, solange die Liste leer ist. */
        leer?: string;
        aktion?: Snippet;
        children?: Snippet;
    }

    let { titel, titelVersteckt = false, anzahl, hinweis, leer, aktion, children }: Props = $props();
    const id = $props.id();
</script>

<section aria-labelledby={id} class="flex flex-col gap-3">
    <!-- Der Text braucht 16 rem; ist daneben kein Platz für die Aktion, rutscht sie darunter. -->
    <div class="flex flex-wrap items-end justify-between gap-x-4 gap-y-3">
        <div class="min-w-0 flex-[1_1_16rem]">
            <h2 {id} class="text-base font-medium text-on-surface {titelVersteckt ? 'sr-only' : ''}">
                {titel}
                {#if anzahl !== undefined}<span class="font-normal text-on-surface-variant">({anzahl})</span>{/if}
            </h2>
            {#if hinweis}<p class="text-sm text-on-surface-variant">{hinweis}</p>{/if}
        </div>
        {@render aktion?.()}
    </div>
    <!-- Ohne overflow-hidden: Es schnitte in den runden Ecken die Tippflächen der Knöpfe ab. Die
         erste und die letzte Zeile runden ihre Ecken selbst (ListenZeile). -->
    <ul class="divide-y divide-outline-variant/60 rounded-xl border border-outline-variant/60">
        {@render children?.()}
        {#if leer}
            <li class="px-4 py-4 text-sm text-on-surface-variant">{leer}</li>
        {/if}
    </ul>
</section>
