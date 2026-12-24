<!-- FaecherImport.svelte – welche Lehrkraft welche Fächer unterrichten kann, aus einer Excel-Datei.
     Fächer, die das Programm nicht kennt, nennt der Dialog danach. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import { anzahl } from "./ablaufTexte";
    import type { Steuerung } from "./useJahresstand.svelte";

    let { ablauf, onclose }: { ablauf: Steuerung; onclose: () => void } = $props();

    let eingabe: HTMLInputElement;
    let datei = $state<File | null>(null);
    let unbekannt = $state<string[]>([]);

    async function importieren() {
        const gewaehlt = datei;
        if (!gewaehlt) return;
        const geklappt = await ablauf.ausfuehren(
            async () => {
                const ergebnis = await planung.importiereFaecher(gewaehlt);
                unbekannt = ergebnis.unbekannt;
                return ergebnis;
            },
            (e) => `Fächer für ${anzahl(e.lehrkraefte, "Lehrkraft", "Lehrkräfte")} importiert.`
        );
        if (geklappt && unbekannt.length === 0) onclose();
    }
</script>

<Dialog
    titel="Fächer importieren"
    text="Eine Excel-Datei (XLSX) mit den Spalten Kürzel und Fächer, mehrere Fächer mit Komma getrennt. Wer in der Liste steht, bekommt genau diese Fächer, auch wenn vorher andere eingetragen waren."
    {onclose}
    breit
>
    <input
        bind:this={eingabe}
        type="file"
        accept=".xlsx"
        class="hidden"
        aria-label="Liste der Fächer"
        onchange={() => { datei = eingabe.files?.[0] ?? null; unbekannt = []; }}
    />
    {#if unbekannt.length}
        <p role="status" class="text-sm text-on-surface">
            Importiert. Diese Fächer kennt das Programm nicht, sie fehlen: <span class="font-medium">{unbekannt.join(", ")}</span>
        </p>
    {:else}
        <div class="flex flex-wrap items-center gap-3">
            <Button variant="outlined" onclick={() => eingabe.click()} disabled={ablauf.arbeitet}>Datei auswählen</Button>
            <span class="min-w-0 text-sm text-on-surface-variant wrap-anywhere">{datei?.name ?? "Keine Datei gewählt"}</span>
        </div>
    {/if}
    {#snippet aktionen()}
        {#if unbekannt.length}
            <Button variant="text" onclick={onclose}>Fertig</Button>
        {:else}
            <Button variant="text" onclick={onclose} disabled={ablauf.arbeitet}>Abbrechen</Button>
            <Button variant="text" onclick={importieren} disabled={ablauf.arbeitet || !datei}>Importieren</Button>
        {/if}
    {/snippet}
</Dialog>
