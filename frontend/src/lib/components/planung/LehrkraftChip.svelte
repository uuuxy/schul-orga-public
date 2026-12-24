<!-- LehrkraftChip.svelte – Kürzel einer Lehrkraft in einer Zelle der Matrix.
     Gefüllt: zugeteilt. Umrandet: nur gewünscht. Die Ziffer ist die Stufe des Wunsches.
     Mit dem Finger geht jeder Tipp an die Zelle: Ihr Menü teilt zu, entfernt und zeigt das Dossier. -->
<script lang="ts">
    import { matrixState, type LehrkraftImCockpit } from "#lib/state/matrixState.svelte.ts";
    import { deviceState } from "#lib/state/deviceState.svelte.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { istPrioritaet, prioritaetKlasse, prioritaetWort } from "./prioritaet";
    import type { ZellenEintrag } from "./zellenEintraege";

    let { eintrag, isAdmin, onBadgeClick, onZelle, onEntfernen, onHoverEnter, onHoverMove, onHoverLeave }: {
        eintrag: ZellenEintrag;
        isAdmin: boolean;
        onBadgeClick: (kuerzel: string) => void;
        onZelle: () => void;
        onEntfernen: (eintrag: ZellenEintrag) => void;
        onHoverEnter: (e: MouseEvent, lehrkraft: LehrkraftImCockpit) => void;
        onHoverMove: (e: MouseEvent) => void;
        onHoverLeave: () => void;
    } = $props();

    const zugeteilt = $derived(!!eintrag.zuteilung);
    // Aus dem Vorschlag, den die Schulleitung gerade ansieht: noch nicht gespeichert.
    const vorgeschlagen = $derived(eintrag.zuteilung?.id === 0);
    const istEigener = $derived(eintrag.kuerzel === authState.kuerzel);
    const lehrkraft = $derived(matrixState.lehrkraft(eintrag.kuerzel));
    const wort = $derived(prioritaetWort(eintrag.prio));
    // Der Name sagt Screenreadern und Tests, was der Chip zeigt: „FLA, zugeteilt, Wunsch Sehr gern“.
    const name = $derived([eintrag.kuerzel, vorgeschlagen ? "vorgeschlagen" : zugeteilt ? "zugeteilt" : "", wort ? `Wunsch ${wort}` : ""].filter(Boolean).join(", "));
    const herkunft = $derived(!zugeteilt || vorgeschlagen ? "" : eintrag.zuteilung?.herkunft === "vorschlag" ? " (aus dem Vorschlag)" : " (von Hand)");
    const hinweis = $derived(isAdmin ? `${name}${herkunft} · Klicken für Dossier, Ziehen zum Zuteilen` : name);

    function ziehen(e: DragEvent) {
        if (!isAdmin) return;
        e.stopPropagation();
        e.dataTransfer?.setData("text/plain", JSON.stringify({ user_kuerzel: eintrag.kuerzel, zuteilung_id: eintrag.zuteilung?.id || null }));
    }
    // Lehrkräfte: Der Klick geht an die Zelle, dort ändern sie ihren eigenen Wunsch.
    function klick() {
        if (isAdmin) onBadgeClick(eintrag.kuerzel);
        else onZelle();
    }
    function entfernen(e: Event) {
        e.stopPropagation();
        onHoverLeave();
        onEntfernen(eintrag);
    }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<span role="listitem" aria-label={name} title={hinweis} draggable={isAdmin}
    ondragstart={ziehen} ondragend={(e) => e.stopPropagation()}
    onmouseenter={(e) => { if (isAdmin && lehrkraft) onHoverEnter(e, lehrkraft); }}
    onmousemove={onHoverMove} onmouseleave={onHoverLeave}
    onclick={klick}
    class="relative inline-flex select-none items-center gap-1 rounded-lg border text-xs font-medium transition-shadow
        {zugeteilt ? `bg-primary-container text-on-primary-container ${vorgeschlagen ? 'border-dashed border-primary' : 'border-transparent'}` : `bg-surface text-on-surface ${istEigener ? 'border-primary' : 'border-outline'}`}
        {isAdmin ? 'cursor-grab hover:shadow-md' : ''}
        {deviceState.isTouch ? 'py-1 pl-1.5 pr-2.5 text-sm' : 'pointer-events-auto py-0.5 pl-1 pr-2'}">
    {#if istPrioritaet(eintrag.prio)}
        <span class="flex h-4 w-4 items-center justify-center rounded-full text-label-small font-bold {prioritaetKlasse(eintrag.prio)}">{eintrag.prio}</span>
    {/if}
    <span class="whitespace-nowrap">{eintrag.kuerzel}</span>
    <!-- Nur an Zuteilungen: Ihren Wunsch löscht die Lehrkraft selbst. -->
    {#if isAdmin && zugeteilt && !vorgeschlagen && !deviceState.isTouch}
        <button type="button" onclick={entfernen}
            aria-label="Zuteilung von {eintrag.kuerzel} entfernen"
            class="ml-0.5 flex h-4 w-4 items-center justify-center rounded-full text-label-small leading-none hover:bg-on-surface/10">✕</button>
    {/if}
    {#if lehrkraft?.hinweis}
        <span class="absolute -right-1 -top-1 h-2 w-2 rounded-full bg-error" title="Hinweis an die Schulleitung"></span>
    {/if}
</span>
