<!--
    Menue.svelte – das M3-Menü: Aktionen an einem Auslöser, wie die Rolle im Teilen-Dialog von
    Google Drive („Bearbeiter ▾“: Betrachter · Kommentator · Bearbeiter | Zugriff entfernen).

    Grundlage ist das native Popover (popover="auto"): Es liegt über allem, auch über Rändern, die
    abschneiden würden, schließt mit Escape und mit einem Klick daneben, und der Fokus kehrt zum
    Auslöser zurück. Es steht unter dem Auslöser, bündig mit dessen Ende (an breiten Auslösern mit
    dem Anfang, „amAnfang“), und darüber, wenn unten der Platz fehlt. Gestalt nach Material 3: Fläche surface-container, Rundung 4 px, Schatten
    Stufe 2, Breite 112 bis 280 px, Einträge 48 px hoch. Ist ein Eintrag eine Wahl (gewaehlt
    gesetzt), steht vor dem gewählten ein Häkchen; ein Eintrag mit href ist ein Link. „kopf“ steht
    als Text über den Einträgen. Tastatur: Pfeiltasten, Pos1 und Ende wandern, Tab schließt.
-->
<script lang="ts" module>
    import type { IconName } from "./iconNamen";

    export interface MenueEintrag {
        label: string;
        icon?: IconName;
        /** Ein Ziel statt einer Aktion. */
        href?: string;
        /** Gesetzt, wenn der Eintrag eine Wahl ist (menuitemradio): true beim gewählten. */
        gewaehlt?: boolean;
        /** Trennlinie vor dem Eintrag, etwa vor „Entfernen“. */
        trenner?: boolean;
        aktion?: () => void;
    }

    /** Was der Auslöser braucht: Er öffnet das Menü und sagt es Screenreadern an. */
    export interface AusloeserAttribute {
        id: string;
        popovertarget: string;
        "aria-haspopup": "menu";
        "aria-expanded": boolean;
        "aria-controls": string;
    }
</script>

<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "#lib/components/ui/Icon.svelte";

    interface Props {
        /** Name des Menüs für Screenreader, etwa „Rolle von anna@schule.test“. */
        label: string;
        /** Eine Zeile Text über den Einträgen, etwa wer angemeldet ist. */
        kopf?: string;
        eintraege: MenueEintrag[];
        ausloeser: Snippet<[AusloeserAttribute]>;
        amAnfang?: boolean;
    }

    let { label, kopf, eintraege, ausloeser, amAnfang = false }: Props = $props();
    const id = $props.id();
    let menue: HTMLDivElement;
    let offen = $state(false);
    /** Vor allen Einträgen bleibt Platz, sobald einer ein Häkchen oder ein Symbol hat. */
    const mitSymbol = $derived(eintraege.some((e) => e.icon || e.gewaehlt !== undefined));

    const knoepfe = () => [...menue.querySelectorAll<HTMLElement>('[role^="menuitem"]')];

    function platzieren() {
        const anker = document.getElementById(`${id}-ausloeser`);
        if (!anker) return;
        const a = anker.getBoundingClientRect();
        const m = menue.getBoundingClientRect();
        const top = a.bottom + m.height <= innerHeight - 8 ? a.bottom : Math.max(8, a.top - m.height);
        menue.style.top = `${top}px`;
        menue.style.left = `${Math.min(Math.max(8, amAnfang ? a.left : a.right - m.width), innerWidth - m.width - 8)}px`;
    }

    function vorDemOeffnen(e: ToggleEvent) {
        if (e.newState !== "open") return;
        // Sichtbar wird das Menü erst nach diesem Ereignis. Vor dem ersten Bild ist es messbar und
        // steht schon an seinem Platz: kein Sprung. (Ein Microtask liefe beim Klick auf den
        // Auslöser zu früh, noch bevor der Browser das Menü zeigt.)
        requestAnimationFrame(() => {
            platzieren();
            const alle = knoepfe();
            (alle.find((k) => k.getAttribute("aria-checked") === "true") ?? alle[0])?.focus({ preventScroll: true });
        });
    }

    // Scrollt die Seite oder ändert sich das Fenster, stünde das Menü neben seinem Auslöser.
    $effect(() => {
        if (!offen) return;
        const schliessen = (e: Event) => {
            if (!menue.contains(e.target as Node)) menue.hidePopover();
        };
        addEventListener("scroll", schliessen, true);
        addEventListener("resize", schliessen);
        return () => {
            removeEventListener("scroll", schliessen, true);
            removeEventListener("resize", schliessen);
        };
    });

    // Ändern andere etwas, während das Menü offen ist, wächst es: Auch dann bleibt es ganz im Bild.
    $effect(() => {
        if (offen && eintraege.length) platzieren();
    });

    function tasten(e: KeyboardEvent) {
        if (e.key === "Tab") menue.hidePopover();
        const alle = knoepfe();
        const jetzt = alle.indexOf(document.activeElement as HTMLElement);
        const ziele: Record<string, number> = {
            ArrowDown: (jetzt + 1) % alle.length,
            ArrowUp: jetzt <= 0 ? alle.length - 1 : jetzt - 1,
            Home: 0,
            End: alle.length - 1,
        };
        if (!(e.key in ziele)) return;
        e.preventDefault();
        alle[ziele[e.key]].focus();
    }

    function waehle(eintrag: MenueEintrag) {
        menue.hidePopover();
        eintrag.aktion?.();
    }
</script>

{@render ausloeser({
    id: `${id}-ausloeser`,
    popovertarget: `${id}-menue`,
    "aria-haspopup": "menu",
    "aria-expanded": offen,
    "aria-controls": `${id}-menue`,
})}

<div
    bind:this={menue}
    id="{id}-menue"
    popover="auto"
    role="menu"
    tabindex="-1"
    aria-label={label}
    onbeforetoggle={vorDemOeffnen}
    ontoggle={(e) => (offen = e.newState === "open")}
    onkeydown={tasten}
    class="fixed inset-auto m-0 min-w-28 max-w-70 rounded-sm border-0 bg-surface-container p-0 py-2 text-on-surface shadow-elevation-2"
>
    {#if kopf}<p role="presentation" class="px-3 pt-1 pb-3 text-sm text-on-surface-variant wrap-anywhere">{kopf}</p>{/if}
    {#each eintraege as eintrag (eintrag.label)}
        {#if eintrag.trenner}
            <div role="separator" class="my-2 h-px bg-outline-variant"></div>
        {/if}
        <!-- Mit href ein Link, sonst ein Knopf; beide sehen gleich aus. -->
        <svelte:element
            this={eintrag.href ? "a" : "button"}
            href={eintrag.href}
            type={eintrag.href ? undefined : "button"}
            role={eintrag.gewaehlt === undefined ? "menuitem" : "menuitemradio"}
            aria-checked={eintrag.gewaehlt}
            tabindex="-1"
            class="m3-state flex h-12 w-full items-center gap-3 px-3 text-left text-sm text-on-surface no-underline -outline-offset-2"
            onclick={() => waehle(eintrag)}
        >
            {#if mitSymbol}
                <span class="h-6 w-6 shrink-0 text-on-surface-variant">
                    {#if eintrag.gewaehlt}<Icon name="check" groesse={24} />{:else if eintrag.icon}<Icon name={eintrag.icon} groesse={24} />{/if}
                </span>
            {/if}
            {eintrag.label}
        </svelte:element>
    {/each}
</div>
