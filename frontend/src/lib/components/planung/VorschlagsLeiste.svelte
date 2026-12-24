<!-- VorschlagsLeiste.svelte – steht über der Matrix, solange der automatische Vorschlag zu sehen ist
     (M3 Banner): was er bringt, die drei Ansichten, Übernehmen und Beenden. -->
<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { fehlertext } from "#lib/api/errors.ts";
    import { planung } from "#lib/api/planung.ts";
    import SegmentedToggle from "#lib/components/common/SegmentedToggle.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import type { Vorschlag } from "#lib/models/api.gen.ts";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import { uiState } from "#lib/state/uiState.svelte.ts";
    import type { Vorschlagsansicht } from "./vorschlag";

    let { vorschlag, ansicht = $bindable() }: { vorschlag: Vorschlag; ansicht: Vorschlagsansicht } = $props();

    const ANSICHTEN: { value: Vorschlagsansicht; label: string }[] = [
        { value: "matrix", label: "Matrix" },
        { value: "zuteilungen", label: "Zuteilungen" },
        { value: "offen", label: "Offen" },
    ];
    const bilanz = (v: Vorschlag) => `${v.zuteilungen.length} zugeteilt, ${v.konflikte.length + v.voll.length + v.luecken.length} noch offen`;
    let laeuft = $state(false);

    onMount(() => {
        ansicht = "matrix";
    });

    // Ein neuer Wunsch oder eine Zuteilung von Hand ändert den Vorschlag, auch aus einem anderen Fenster.
    let ersterLauf = true;
    $effect(() => {
        void [matrixState.wuensche, matrixState.zuteilungen];
        if (!ersterLauf) untrack(() => void matrixState.zeigeVorschlag());
        ersterLauf = false;
    });

    async function uebernehmen(): Promise<void> {
        laeuft = true;
        try {
            const uebernommen = await planung.uebernimmVorschlag(uiState.schoolYear);
            toastState.addToast(`Vorschlag übernommen: ${bilanz(uebernommen)}.`, "success");
            matrixState.beendeVorschlag();
            await matrixState.laden();
        } catch (e) {
            toastState.addToast(fehlertext(e, "Der Vorschlag konnte nicht übernommen werden."), "error");
        } finally {
            laeuft = false;
        }
    }
</script>

<section aria-label="Vorschlag" class="mb-3 flex max-md:mr-4 flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-xl bg-surface-container px-4 py-3">
    <div class="min-w-0 flex-[1_1_20rem]">
        <p class="text-sm font-medium text-on-surface">Vorschlag: {bilanz(vorschlag)}</p>
        <p class="text-sm text-on-surface-variant">
            Der stärkste Wunsch zählt, niemand bekommt mehr als sein Deputat. Was Sie von Hand zugeteilt haben, bleibt. Erst „Übernehmen“ speichert,
            für alle Klassen.
        </p>
    </div>
    <SegmentedToggle options={ANSICHTEN} bind:value={ansicht} />
    <div class="ml-auto flex gap-2">
        <Button variant="text" onclick={matrixState.beendeVorschlag}>Beenden</Button>
        <Button onclick={uebernehmen} disabled={laeuft}>Übernehmen</Button>
    </div>
</section>
