<!-- MatrixTabelle.svelte – die Matrix selbst: Zeilen sind Fächer, Spalten Klassen. Die Köpfe sagen
     der Schulleitung, wie viele Stunden noch offen sind; Lehrkräfte sehen das nicht, ihnen
     zeigt der Server die Zuteilungen erst nach der Veröffentlichung.
     Alle Zellen teilen sich ein Menü: Es richtet sich an der Zelle aus, die es geöffnet hat. -->
<script lang="ts">
    import Menue from "#lib/components/ui/Menue.svelte";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import MatrixCell from "./MatrixCell.svelte";
    import MatrixHeaderRow from "./MatrixHeaderRow.svelte";
    import { offenText } from "./offeneStunden";
    import type { createWishMatrixLogic } from "./useWishMatrix.svelte";
    import { zellenEintraege, type ZellenEintrag } from "./zellenEintraege";
    import { zellenpfeil } from "./zellenfokus";
    import { wunschmenue, zuteilungsmenue } from "./zellenmenue";
    import { istOberstufe } from "./zweige";

    let { vm, readOnly }: { vm: ReturnType<typeof createWishMatrixLogic>; readOnly: boolean } = $props();

    const wuenscheDerZelle = $derived(vm.zelle ? (vm.matrix[vm.zelle.classId]?.[vm.zelle.subjectId] ?? []) : []);
    const meinWunsch = $derived(wuenscheDerZelle.find((w) => w.user_kuerzel === authState.kuerzel) ?? null);
    const eintraege = $derived.by(() => {
        if (!vm.zelle) return [];
        const { classId, subjectId } = vm.zelle;
        if (!vm.isAdmin) return wunschmenue(meinWunsch?.priority ?? null, { waehlen: (stufe) => void matrixState.wuenschen(classId, subjectId, stufe), loeschen: loescheWunsch });
        return zuteilungsmenue(zellenEintraege(wuenscheDerZelle, matrixState.zuteilungenIn(classId, subjectId)), {
            zuteilen: (kuerzel) => void matrixState.teileZu(classId, subjectId, kuerzel),
            andere: () => (vm.zuteilenIn = { classId, subjectId }),
            dossier: vm.handleBadgeClick,
            entfernen: (e: ZellenEintrag) => { if (e.zuteilung) void matrixState.entferneZuteilung(e.zuteilung.id); },
        });
    });

    // Tab hält einmal in der Matrix: an der Zelle, die zuletzt den Fokus hatte, sonst an der ersten.
    let zuletzt = $state("");
    const offeneZellen = $derived(readOnly ? [] : vm.filteredSubjects.flatMap((f) => vm.filteredClasses
        .filter((k) => (vm.isAdmin && !istOberstufe(k)) || matrixState.stundenIn(k.id, f.id) > 0 || (vm.matrix[k.id]?.[f.id]?.length ?? 0) > 0)
        .map((k) => `${k.id}-${f.id}`)));
    const tabstopp = $derived(offeneZellen.includes(zuletzt) ? zuletzt : offeneZellen[0]);

    function loescheWunsch() {
        if (meinWunsch) void matrixState.loescheWunsch(meinWunsch.id);
    }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div onkeydown={zellenpfeil} class="matrix-scroll min-h-0 flex-1 overflow-auto">
    <Menue label={vm.isAdmin ? "Zuteilen" : "Wunsch für diese Zelle"} {eintraege} amAnfang>
    {#snippet ausloeser(verbindung)}
    <table class="w-full min-w-full border-separate border-spacing-0">
        <MatrixHeaderRow klassen={vm.logic.spalten.spalten} jeKlasse={vm.isAdmin ? vm.logic.jeSpalte : null} gesamt={vm.logic.gesamt} />
        <tbody class="relative bg-surface">
            {#each vm.filteredSubjects as fach (fach.id)}
                <tr class="matrix-row group">
                    <th scope="row" class="sticky left-0 z-10 border-b border-r border-outline-variant bg-surface py-4 pl-0 pr-3 text-left text-sm font-medium text-on-surface transition-colors group-hover:bg-surface-container-low max-sm:w-36 max-sm:min-w-36 max-sm:whitespace-normal sm:whitespace-nowrap">
                        <span class="block">{fach.name}</span>
                        {#if vm.isAdmin}
                            <span class="mt-0.5 block text-label-small font-normal text-on-surface-variant">{offenText(vm.logic.jeFach[fach.id])}</span>
                        {/if}
                    </th>
                    {#each vm.logic.spalten.spalten as spalte (spalte.id)}
                        {const klasse = $derived(vm.logic.spalten.klasseIn(spalte, fach))}
                        {const schluessel = $derived(`${klasse.id}-${fach.id}`)}
                        {const wuensche = $derived(vm.matrix[klasse.id]?.[fach.id] ?? [])}
                        {const aktiv = $derived(vm.zelle?.classId === klasse.id && vm.zelle?.subjectId === fach.id)}
                        <MatrixCell
                            wishes={wuensche}
                            zuteilungen={matrixState.zuteilungenIn(klasse.id, fach.id)}
                            stunden={matrixState.stundenIn(klasse.id, fach.id)}
                            kurse={istOberstufe(klasse)}
                            eigenerName={klasse === spalte ? undefined : klasse.name}
                            classId={klasse.id}
                            subjectId={fach.id}
                            bezeichnung={`${fach.name}, ${klasse.name}`}
                            isAdmin={vm.isAdmin}
                            {readOnly}
                            menue={{ ...verbindung, id: aktiv ? verbindung.id : undefined, "aria-expanded": aktiv && verbindung["aria-expanded"] }}
                            tabstopp={tabstopp === schluessel}
                            onOeffnen={() => (vm.zelle = { classId: klasse.id, subjectId: fach.id })}
                            onFokus={() => (zuletzt = schluessel)}
                            onHoverEnter={vm.handleHoverEnter}
                            onHoverMove={vm.handleHoverMove}
                            onHoverLeave={vm.handleHoverLeave}
                            onBadgeClick={vm.handleBadgeClick}
                        />
                    {/each}
                </tr>
            {/each}
        </tbody>
    </table>
    {/snippet}
    </Menue>
</div>

<style>
    /* Zeilen-Hover als Schicht über der Zelle: Der Ton der Zelle (Kandidat, Konflikt) bleibt
       sichtbar; color-mix folgt automatisch dem Dunkelmodus. */
    :global(.matrix-row:hover > td) {
        background-image: linear-gradient(color-mix(in srgb, var(--color-tertiary) 6%, transparent), color-mix(in srgb, var(--color-tertiary) 6%, transparent));
    }

    .matrix-scroll {
        scrollbar-width: thin;
        scrollbar-color: var(--color-outline-variant) transparent;
    }
</style>
