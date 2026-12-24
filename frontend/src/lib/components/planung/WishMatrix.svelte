<!-- WishMatrix.svelte – Hauptkomponente der Wunschmatrix. -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import { fade } from "svelte/transition";
    import { matrixState, type Ansicht } from "#lib/state/matrixState.svelte.ts";
    import { createWishMatrixLogic } from "./useWishMatrix.svelte";
    import type { Klassenfilter } from "./klassenfilter.svelte";
    import LehrkraefteLeiste from "./LehrkraefteLeiste.svelte";
    import MatrixToolbar from "./MatrixToolbar.svelte";
    import MatrixToolbarMenu from "./MatrixToolbarMenu.svelte";
    import MatrixTabelle from "./MatrixTabelle.svelte";
    import VorschlagsLeiste from "./VorschlagsLeiste.svelte";
    import VorschlagsListe from "./VorschlagsListe.svelte";
    import type { Vorschlagsansicht } from "./vorschlag";
    import WishMatrixOverlays from "./WishMatrixOverlays.svelte";

    interface Props {
        ansicht: Ansicht;
        readOnly?: boolean;
        /** Im Assistenten: Zweig, Jahrgang und Fächer wählt er; im Cockpit filtert die Werkzeugleiste. */
        klassenfilter?: Klassenfilter;
        nurMeineFaecher?: boolean;
        /** Adresse der Planungsseite, für den Pfeil vor dem Titel. */
        zurueck?: string;
    }

    let { ansicht, readOnly = false, klassenfilter, nurMeineFaecher = false, zurueck }: Props = $props();

    const vm = createWishMatrixLogic({
        ansicht: () => ansicht,
        nurMeineFaecher: () => nurMeineFaecher,
        klassenfilter: () => klassenfilter,
    });

    let vorschlagsansicht = $state<Vorschlagsansicht>("matrix");
</script>

<!-- Im Vollbild deckt sie Navigation und Kopf zu; Dossier und Meldungen liegen darüber. -->
<div class="flex bg-surface {vm.isFullscreen ? 'fixed inset-0 z-40' : 'relative h-full w-full'}">

    <div class="flex h-full w-full min-w-0 flex-1 flex-col pt-4 pl-4 sm:pl-6" transition:fade={{ duration: 200 }}>
        {#if vm.isAdmin}
            <div class="mb-3 flex shrink-0 items-center gap-2 pr-6">
                {#if zurueck}
                    <a href={zurueck} class="btn-icon -ml-2" aria-label="Zurück zur Planung"><Icon name="arrow_back" groesse={24} /></a>
                {/if}
                <h1 class="flex-1 select-none text-2xl text-on-surface">Cockpit</h1>
                <!-- Das iPhone kennt kein Vollbild für Webseiten. -->
                {#if document.fullscreenEnabled}
                    <button type="button" onclick={vm.toggleFullscreen} class="btn-icon" aria-label={vm.isFullscreen ? "Vollbild beenden" : "Vollbild"}>
                        <Icon name={vm.isFullscreen ? "fullscreen_exit" : "fullscreen"} groesse={24} />
                    </button>
                {/if}
                <MatrixToolbarMenu bind:leisteOffen={vm.leisteOffen} bind:uebersichtOffen={vm.uebersichtOffen} />
            </div>
            <MatrixToolbar logic={vm.logic} />
        {/if}

        {#if matrixState.vorschlag}
            <VorschlagsLeiste vorschlag={matrixState.vorschlag} bind:ansicht={vorschlagsansicht} />
        {/if}

        {#if matrixState.vorschlag && vorschlagsansicht !== "matrix"}
            <div class="mb-4 min-h-0 flex-1">
                <VorschlagsListe vorschlag={matrixState.vorschlag} ansicht={vorschlagsansicht} klassen={vm.filteredClasses} faecher={vm.filteredSubjects} />
            </div>
        {:else if matrixState.errorMsg || (matrixState.loading && matrixState.classes.length === 0)}
            <div class="pr-4 sm:pr-6">
                <Ladezustand laedt={!matrixState.errorMsg} fehler={matrixState.errorMsg} onerneut={() => matrixState.laden()} />
            </div>
        {:else if vm.logic.klassenfilter.klassen.length === 0}
            <Leerzustand icon="groups" titel="Keine Klassen für diese Filter" />
        {:else if vm.filteredSubjects.length === 0}
            <Leerzustand icon="groups" titel="Kein Fach mit Stunden in diesen Klassen" hinweis="Ein anderer Zweig, Jahrgang oder ein anderes Fach im Filter zeigt mehr." />
        {:else}
            <MatrixTabelle {vm} {readOnly} />
        {/if}
    </div>

    {#if vm.isAdmin && vm.leisteOffen && !vm.schmal}
        <div class="w-72 shrink-0 pl-2 pr-6 pt-4">
            <LehrkraefteLeiste zelle={vm.zelle} onwaehle={vm.handleBadgeClick} />
        </div>
    {/if}
</div>

<!-- Übersicht und Dossier sind Werkzeuge des Cockpits; die Lehrer-Ansicht lädt sie nicht. -->
{#if vm.isAdmin}
    <WishMatrixOverlays {vm} />
{/if}
