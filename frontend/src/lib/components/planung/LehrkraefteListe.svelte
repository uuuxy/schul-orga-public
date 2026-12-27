<!-- LehrkraefteListe.svelte – die Lehrkräfte mit zugeteilten Stunden und Soll, zum Suchen und
     Auswählen: in der Lehrkräfte-Leiste neben der Matrix und im Blatt „Lehrkraft zuteilen“. -->
<script lang="ts">
    import Suchfeld from "#lib/components/ui/Suchfeld.svelte";
    import { matrixState } from "#lib/state/matrixState.svelte.ts";
    import { lehrkraftName } from "#lib/utils/lehrkraft.ts";
    import { auslastungKlasse, lehrkraefteFuer, type Zelle } from "./lehrkraefte";
    import { prioritaetKlasse, prioritaetWort } from "./prioritaet";
    import { stundenText } from "./stundenText";

    interface Props {
        /** Die Zelle, um die es geht: Wer sie sich wünscht, steht oben, mit der Stufe. */
        zelle: Zelle | null;
        /** Kürzel, die nicht zur Wahl stehen: wer in der Zelle schon zugeteilt ist. */
        ohne?: string[];
        /** In eine Zelle ziehen teilt zu (nur neben der Matrix). */
        ziehbar?: boolean;
        onwaehle: (kuerzel: string) => void;
    }

    let { zelle, ohne = [], ziehbar = false, onwaehle }: Props = $props();
    let suche = $state("");
    const waehlbar = $derived(matrixState.lehrkraefte.filter((l) => !ohne.includes(l.kuerzel)));
    const wuensche = $derived(zelle ? matrixState.wuenscheIn(zelle.classId, zelle.subjectId) : []);
    const lehrkraefte = $derived(lehrkraefteFuer(waehlbar, wuensche, suche));

    function ziehen(e: DragEvent, kuerzel: string): void {
        if (!e.dataTransfer) return;
        e.dataTransfer.setData("text/plain", JSON.stringify({ user_kuerzel: kuerzel }));
        e.dataTransfer.effectAllowed = "copy";
    }

    function taste(e: KeyboardEvent, kuerzel: string): void {
        if (e.key !== "Enter" && e.key !== " ") return;
        e.preventDefault();
        onwaehle(kuerzel);
    }
</script>

<div class="px-4 pb-3">
    <Suchfeld bind:value={suche} label="Lehrkraft suchen" platzhalter="Kürzel oder Name" />
</div>
<ul aria-label="Lehrkräfte" class="min-h-0 flex-1 overflow-y-auto pb-3">
    {#each lehrkraefte as l (l.kuerzel)}
        <li aria-label="{l.kuerzel}, {stundenText(l.zugeteilt)} von {stundenText(l.soll)} Stunden zugeteilt" draggable={ziehbar} ondragstart={(e) => ziehen(e, l.kuerzel)}>
            <!-- Kein <button>: Firefox lässt sich an Knöpfen nicht ziehen. -->
            <div role="button" tabindex="0" onclick={() => onwaehle(l.kuerzel)} onkeydown={(e) => taste(e, l.kuerzel)}
                class="m3-state flex min-h-12 items-center gap-3 px-4 py-2 -outline-offset-2 {ziehbar ? 'cursor-grab' : 'cursor-pointer'}">
                <span class="min-w-0 flex-1">
                    <span class="block text-base text-on-surface">{l.kuerzel}</span>
                    {#if lehrkraftName(l)}<span class="block truncate text-xs text-on-surface-variant">{lehrkraftName(l)}</span>{/if}
                </span>
                {#if l.stufe}
                    <span class="flex items-center gap-1.5 text-xs text-on-surface-variant">
                        <span class="flex h-5 w-5 items-center justify-center rounded-full text-label-small font-bold {prioritaetKlasse(l.stufe)}">{l.stufe}</span>
                        <span class={ziehbar ? "sr-only" : ""}>{prioritaetWort(l.stufe)}</span>
                    </span>
                {/if}
                <span class="rounded-full px-2 py-0.5 text-xs font-medium tabular-nums {auslastungKlasse(l.zugeteilt, l.soll)}">{stundenText(l.zugeteilt)}/{stundenText(l.soll)}</span>
            </div>
        </li>
    {:else}
        <li class="px-4 py-3 text-sm text-on-surface-variant">Keine Lehrkraft gefunden</li>
    {/each}
</ul>
