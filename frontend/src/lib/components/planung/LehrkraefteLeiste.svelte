<!-- LehrkraefteLeiste.svelte – die Lehrkräfte neben der Matrix, mit zugeteilten Stunden und Soll. In
     eine Zelle ziehen teilt zu; eine Zuteilung zurück in die Leiste ziehen entfernt sie. Auf
     schmalen Bildschirmen steht dieselbe Liste in einem Blatt (LehrkraefteBlatt). -->
<script lang="ts">
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import LehrkraefteListe from "./LehrkraefteListe.svelte";
    import type { Zelle } from "./lehrkraefte";

    let { zelle, onwaehle }: { zelle: Zelle | null; onwaehle: (kuerzel: string) => void } = $props();

    const zellenName = $derived.by(() => {
        const klasse = matrixState.classes.find((k) => k.id === zelle?.classId)?.name;
        const fach = matrixState.subjects.find((f) => f.id === zelle?.subjectId)?.name;
        return klasse && fach ? `${fach}, ${klasse}` : "";
    });

    function zurueckInDieLeiste(e: DragEvent): void {
        e.preventDefault();
        try {
            const daten = JSON.parse(e.dataTransfer?.getData("text/plain") || "{}");
            if (daten.zuteilung_id) void matrixState.entferneZuteilung(daten.zuteilung_id);
        } catch {
            // Fremde Drag-Daten (kein JSON) ignorieren.
        }
    }
</script>

<aside aria-label="Lehrkräfte-Leiste" class="flex h-full min-h-0 flex-col overflow-hidden rounded-t-2xl bg-surface-container-low"
    ondragover={(e) => e.preventDefault()} ondrop={zurueckInDieLeiste}>
    <div class="px-4 pb-3 pt-4">
        <h2 class="text-base font-medium text-on-surface">Lehrkräfte</h2>
        <p class="mt-1 text-xs text-on-surface-variant">
            {zellenName ? `${zellenName}: Wer sich die Zelle wünscht, steht oben.` : "In eine Zelle ziehen teilt zu, zurück hierher entfernt die Zuteilung."}
        </p>
    </div>
    <LehrkraefteListe {zelle} ziehbar {onwaehle} />
</aside>
