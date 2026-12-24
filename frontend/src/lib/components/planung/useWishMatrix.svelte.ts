/**
 * useWishMatrix.svelte.ts – Reaktiver State-Controller für die Wunschmatrix-UI.
 */
import { onMount, untrack } from "svelte";
import { MediaQuery } from "svelte/reactivity";
import { matrixState, type Ansicht, type LehrkraftImCockpit } from "#lib/state/matrixState.svelte.ts";
import { matrixLive } from "#lib/state/matrixLive.ts";
import { createMatrixLogic } from "./wishMatrixLogic.svelte";
import type { Klassenfilter } from "./klassenfilter.svelte";
import type { Zelle } from "./lehrkraefte";
import { uiState } from "#lib/state/uiState.svelte.ts";
import { deviceState } from "#lib/state/deviceState.svelte.ts";

interface WishMatrixOptions {
    ansicht: () => Ansicht;
    nurMeineFaecher: () => boolean;
    klassenfilter: () => Klassenfilter | undefined;
}

export function createWishMatrixLogic(opts: WishMatrixOptions) {
    const logic = createMatrixLogic(opts.nurMeineFaecher, opts.klassenfilter);

    // UI state
    let isFullscreen = $state(false);
    let zelle = $state<Zelle | null>(null); // zuletzt geöffnet: Ihr Menü ist offen, die Leiste nennt, wer sie sich wünscht
    let zuteilenIn = $state<Zelle | null>(null); // „Andere Lehrkraft zuteilen …“
    // Die Lehrkräfte neben der Matrix. Wo der Platz fehlt (M3: unter 840 Pixeln), fängt sie
    // geschlossen an und liegt als Blatt darüber.
    const schmal = new MediaQuery("width < 840px");
    let leisteOffen = $derived(!schmal.current);
    let kurzinfo = $state<{ lehrkraft: LehrkraftImCockpit; x: number; y: number } | null>(null);
    let uebersichtOffen = $state(false);
    let selectedTeacherForSidebar = $state("");
    let isSidebarOpen = $state(false);
    let matrixContainer = $state<HTMLElement | undefined>(undefined);

    const isAdmin = $derived(opts.ansicht() === "cockpit");

    // Event handlers
    function toggleFullscreen() {
        if (!matrixContainer) return;
        if (!document.fullscreenElement) {
            matrixContainer.requestFullscreen().catch((err: unknown) => console.error("Fehler beim Fullscreen:", err));
        } else {
            document.exitFullscreen();
        }
    }

    function handleBadgeClick(kuerzel: string) {
        selectedTeacherForSidebar = kuerzel;
        isSidebarOpen = true;
        kurzinfo = null;
    }

    function handleHoverEnter(e: MouseEvent, lehrkraft: LehrkraftImCockpit) {
        kurzinfo = { lehrkraft, x: e.clientX, y: e.clientY };
    }

    function handleHoverMove(e: MouseEvent) {
        if (kurzinfo) {
            kurzinfo.x = e.clientX;
            kurzinfo.y = e.clientY;
        }
    }

    function handleHoverLeave() {
        kurzinfo = null;
    }

    // Beim Öffnen laden, und neu, wenn die Schulleitung das Schuljahr wechselt: Jedes hat eigene
    // Klassen. Den Vorschlag des alten Jahres verlässt sie damit.
    $effect(() => {
        void uiState.schoolYear;
        untrack(() => {
            matrixState.beendeVorschlag();
            void matrixState.laden(opts.ansicht());
        });
    });

    // Lifecycle
    onMount(() => {
        deviceState.init();

        const liveBeenden = matrixLive();

        const handleFullscreenChange = () => {
            isFullscreen = !!document.fullscreenElement;
        };
        document.addEventListener("fullscreenchange", handleFullscreenChange);
        return () => {
            liveBeenden();
            document.removeEventListener("fullscreenchange", handleFullscreenChange);
        };
    });

    return {
        // Matrix logic (filtering, derived data)
        logic,
        get filteredClasses() { return logic.filteredClasses; },
        get filteredSubjects() { return logic.filteredSubjects; },
        get matrix() { return logic.matrix; },

        // UI state
        get isFullscreen() { return isFullscreen; },
        get zelle() { return zelle; },
        set zelle(v) { zelle = v; },
        get zuteilenIn() { return zuteilenIn; },
        set zuteilenIn(v) { zuteilenIn = v; },
        get schmal() { return schmal.current; },
        get leisteOffen() { return leisteOffen; },
        set leisteOffen(v) { leisteOffen = v; },
        get kurzinfo() { return kurzinfo; },
        get uebersichtOffen() { return uebersichtOffen; },
        set uebersichtOffen(v) { uebersichtOffen = v; },
        get selectedTeacherForSidebar() { return selectedTeacherForSidebar; },
        get isSidebarOpen() { return isSidebarOpen; },
        set isSidebarOpen(v) { isSidebarOpen = v; },
        get matrixContainer() { return matrixContainer; },
        set matrixContainer(v) { matrixContainer = v; },
        get isAdmin() { return isAdmin; },

        // Actions
        toggleFullscreen,
        handleBadgeClick,
        handleHoverEnter,
        handleHoverMove,
        handleHoverLeave,
    };
}
