<!--
    ModalWrapper.svelte – Grundlage jedes modalen Fensters: ein natives <dialog>.

    showModal() bringt mit, was ein Overlay aus <div>s nachbauen müsste: Der Fokus bleibt im
    Fenster, der Hintergrund ist für Maus, Tastatur und Screenreader gesperrt, und das Fenster
    liegt über allem anderen. Escape und ein Klick auf die Abdunklung melden onclose; ob das
    Fenster wirklich zugeht, entscheidet der Aufrufer, indem er es nicht mehr rendert.

    Die Gestalt (Fläche, Rundung, Schatten, Innenabstand) kommt über class auf das <dialog>
    selbst: So scrollt zu langer Inhalt im Fenster, und kein Schatten wird abgeschnitten. Für ein
    Fenster mit Überschrift, Text und Aktionen nach M3 gibt es Dialog.svelte.
-->
<script lang="ts">
    import type { Snippet } from "svelte";
    import { fenster } from "#lib/state/fenster.svelte.ts";
    import Snackbar from "./Snackbar.svelte";

    interface Props {
        onclose: () => void;
        children: Snippet;
        /** id der Überschrift, die das Fenster benennt */
        labelledby?: string;
        /** Gestalt des Fensters, z. B. "bg-surface-container-high rounded-3xl p-6" */
        class?: string;
    }

    let { onclose, children, labelledby, class: gestalt = "" }: Props = $props();
    let dialog: HTMLDialogElement;
    const id = $props.id();

    // Svelte entfernt das <dialog>, statt es zu schließen: Der Browser gibt den Fokus dann nicht
    // zurück. Also geht er hier zum Auslöser, außer jemand hat ihn schon woandershin gesetzt.
    $effect(() => {
        const vorher = document.activeElement as HTMLElement | null;
        dialog.showModal();
        const abmelden = fenster.oeffnen(id);
        return () => {
            abmelden();
            if (document.activeElement === document.body) vorher?.focus({ preventScroll: true });
        };
    });

    // Escape: Der Browser würde selbst schließen, an Svelte vorbei. Der Aufrufer entscheidet.
    function abbrechen(e: Event) {
        e.preventDefault();
        onclose();
    }

    // Ein Klick auf die Abdunklung trifft das <dialog> selbst, ein Klick in seinen Innenabstand
    // aber auch. Deshalb zählt die Lage, und zwar beim Drücken wie beim Loslassen: Wer im
    // Textfeld markiert und außerhalb loslässt, will das Fenster nicht schließen.
    let gedruecktAusserhalb = false;

    function ausserhalb(e: MouseEvent): boolean {
        const r = dialog.getBoundingClientRect();
        const drinnen = e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom;
        return e.target === dialog && !drinnen;
    }

    function klick(e: MouseEvent) {
        if (gedruecktAusserhalb && ausserhalb(e)) onclose();
    }
</script>

<dialog
    bind:this={dialog}
    oncancel={abbrechen}
    onclose={onclose}
    onpointerdown={(e) => (gedruecktAusserhalb = ausserhalb(e))}
    onclick={klick}
    aria-labelledby={labelledby}
    class="m-auto border-0 text-on-surface backdrop:bg-scrim/32 {gestalt}"
>
    {@render children()}
    <Snackbar dialog={id} />
</dialog>
