<!-- MatrixCell.svelte – Eine Zelle der Planungsmatrix: Zuteilungen gefüllt, Wünsche umrandet. Solange
     niemand zugeteilt ist, stehen die Stunden des Fachs in dieser Klasse da. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import type { Wish, Zuteilung } from "#lib/models/api.gen.ts";
    import { matrixState, type LehrkraftImCockpit } from "#lib/state/matrixState.svelte.ts";
    import { deviceState } from "#lib/state/deviceState.svelte.ts";
    import LehrkraftChip from "./LehrkraftChip.svelte";
    import { stundenText } from "./stundenText";
    import { zellenEintraege, zellenTon, type ZellenEintrag } from "./zellenEintraege";
    import type { ZellenmenueAttribute } from "./zellenmenue";

    let {
        wishes, zuteilungen = [], stunden, kurse = false, eigenerName, classId, subjectId, bezeichnung, isAdmin, readOnly = false,
        menue, tabstopp, onOeffnen, onFokus,
        onHoverEnter, onHoverMove, onHoverLeave, onBadgeClick
    }: {
        wishes: Wish[];
        zuteilungen?: Zuteilung[];
        stunden: number; // laut Stundentafel, 0: dieses Fach hat die Klasse nicht
        kurse?: boolean; // Spalte der Oberstufe: 0 heißt dann, so viele Kurse hat das Fach nicht
        eigenerName?: string; // heißt anders als die Spalte: das Tutorium 12T3 unter 12GK3
        classId: number;
        subjectId: string;
        bezeichnung: string; // „Fach, Klasse“: benennt die Zelle für Screenreader und Tests
        isAdmin: boolean;
        readOnly?: boolean;
        menue: ZellenmenueAttribute; // verbindet den Knopf der Zelle mit dem Menü der Matrix
        tabstopp: boolean; // hier hält Tab, alle anderen Zellen erreichen die Pfeiltasten
        onOeffnen: () => void;
        onFokus: () => void;
        onHoverEnter: (e: MouseEvent, lehrkraft: LehrkraftImCockpit) => void;
        onHoverMove: (e: MouseEvent) => void;
        onHoverLeave: () => void;
        onBadgeClick: (kuerzel: string) => void;
    } = $props();

    const eintraege = $derived(zellenEintraege(wishes ?? [], zuteilungen));
    const ton = $derived(zellenTon(eintraege, matrixState.konfliktImVorschlag(classId, subjectId)));
    const tonKlasse = $derived(ton === "kandidat" ? "bg-success-container" : ton === "konflikt" ? "bg-error-container" : "bg-surface");
    const zeigeKonflikt = $derived(matrixState.vorschlag !== null && ton === "konflikt");
    const ausserhalb = $derived(stunden === 0 && eintraege.length === 0); // nicht in der Stundentafel
    const offen = $derived(stunden > 0 && zuteilungen.length === 0);
    const canInteract = $derived(((isAdmin && !kurse) || !ausserhalb) && !readOnly);
    let isDragOver = $state(false);
    let knopf = $state<HTMLButtonElement>();

    function entferne(e: ZellenEintrag) {
        if (e.zuteilung) void matrixState.entferneZuteilung(e.zuteilung.id);
    }

    // Aus der Lehrkräfte-Leiste oder von einem Chip: Eine Zuteilung zieht um, sonst wird zugeteilt.
    // Ein Wunsch bleibt, wo die Lehrkraft ihn eingetragen hat.
    function ablegen(e: DragEvent) {
        isDragOver = false;
        if (!isAdmin || !canInteract) return;
        e.preventDefault();
        try {
            const daten = JSON.parse(e.dataTransfer?.getData("text/plain") || "{}");
            if (daten.zuteilung_id) void matrixState.verschiebeZuteilung(daten.zuteilung_id, classId, subjectId);
            else if (daten.user_kuerzel) void matrixState.teileZu(classId, subjectId, daten.user_kuerzel);
        } catch (err) { console.error("[MatrixCell/ablegen]", err); }
    }
    function ueberZelle(e: DragEvent) {
        if (!canInteract) return;
        e.preventDefault();
        isDragOver = true;
    }
</script>

<td
    aria-label={bezeichnung}
    class="relative select-none border-b border-outline-variant text-sm text-on-surface-variant transition-colors duration-150
        {deviceState.isTouch ? 'px-4 py-5' : 'px-3 py-4'}
        {isDragOver ? 'z-20 bg-primary-container outline outline-2 -outline-offset-2 outline-primary' : ausserhalb ? 'bg-surface-container-low' : tonKlasse}
        {canInteract && !isDragOver ? 'cursor-pointer hover:z-10 hover:outline hover:outline-2 hover:-outline-offset-2 hover:outline-outline' : ''}
        {zeigeKonflikt ? 'outline outline-2 -outline-offset-2 outline-error' : ''}"
    ondragenter={ueberZelle} ondragover={ueberZelle} ondragleave={() => { isDragOver = false; }} ondrop={ablegen}
>
    {#if canInteract}
        <!-- Der Knopf füllt die Zelle: ein Klick, ein Fingertipp oder die Eingabetaste öffnet das Menü. -->
        <button type="button" bind:this={knopf} {...menue} data-zelle tabindex={tabstopp ? 0 : -1} onclick={onOeffnen} onfocus={onFokus}
            aria-label="{bezeichnung}: {isAdmin ? 'zuteilen' : 'Wunsch eintragen'}"
            class="absolute inset-0 scroll-ml-40 scroll-mt-20 cursor-pointer -outline-offset-2"></button>
    {/if}
    {#if ausserhalb}
        <div class="pointer-events-none flex min-h-12 items-center justify-center opacity-0 transition-opacity [td:hover_&]:opacity-100">
            <span class="text-label-small text-on-surface-variant">{kurse ? "kein Kurs" : "nicht in der Stundentafel"}</span>
        </div>
    {:else}
        <div class="pointer-events-none relative flex min-h-12 flex-col justify-center gap-0.5">
            {#if eigenerName}<span class="text-center text-label-small font-medium">{eigenerName}</span>{/if}
            {#if eintraege.length > 0}
                <div role="list" class="flex min-h-10 flex-wrap items-center gap-1.5 p-1.5">
                    {#each eintraege as eintrag (eintrag.kuerzel)}
                        <LehrkraftChip {eintrag} {isAdmin} {onBadgeClick} onZelle={() => knopf?.click()} onEntfernen={entferne} {onHoverEnter} {onHoverMove} {onHoverLeave} />
                    {/each}
                </div>
            {/if}
            {#if offen}
                <span class="flex items-center justify-center gap-1 text-xs text-on-surface-variant">
                    {#if zeigeKonflikt}<Icon name="warning" imText vorlesen="Konflikt" class="text-error" />{/if}
                    {stundenText(stunden)} Std.
                </span>
            {/if}
        </div>
    {/if}
</td>
