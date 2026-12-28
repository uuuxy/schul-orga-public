<!-- FaecherImport.svelte – welche Lehrkraft welche Fächer unterrichten kann, aus einer Excel-Datei.
     Was dabei auffiel, nennt der Dialog danach: Fächer, die das Programm nicht kennt, und Kürzel, die
     im Kollegium fehlten. Beides kann ein Tippfehler sein. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import type { Faecherimport } from "#lib/models/api.gen.ts";
    import { anzahl } from "./ablaufTexte";
    import type { Steuerung } from "./useJahresstand.svelte";

    let { ablauf, onclose }: { ablauf: Steuerung; onclose: () => void } = $props();

    let eingabe: HTMLInputElement;
    let datei = $state<File | null>(null);
    let auffaellig = $state.raw<Faecherimport | null>(null);

    async function importieren() {
        const gewaehlt = datei;
        if (!gewaehlt) return;
        const geklappt = await ablauf.ausfuehren(
            async () => {
                const ergebnis = await planung.importiereFaecher(gewaehlt);
                if (ergebnis.unbekannt.length || ergebnis.neu.length) auffaellig = ergebnis;
                return ergebnis;
            },
            (e) => `Fächer für ${anzahl(e.lehrkraefte, "Lehrkraft", "Lehrkräfte")} importiert.`
        );
        if (geklappt && !auffaellig) onclose();
    }
</script>

<Dialog
    titel="Fächer importieren"
    text={auffaellig
        ? "Der Import ist fertig. Bitte sehen Sie noch einmal in die Datei:"
        : "Eine Excel-Datei (XLSX) mit den Spalten Kürzel und Fächer, mehrere Fächer mit Komma getrennt. Wer in der Liste steht, bekommt genau diese Fächer, auch wenn vorher andere eingetragen waren."}
    {onclose}
    breit
>
    <input
        bind:this={eingabe}
        type="file"
        accept=".xlsx"
        class="hidden"
        aria-label="Liste der Fächer"
        onchange={() => { datei = eingabe.files?.[0] ?? null; }}
    />
    {#if auffaellig}
        <div role="status" class="space-y-3 text-sm text-on-surface">
            {#if auffaellig.unbekannt.length}
                <p>Diese Fächer kennt das Programm nicht, sie fehlen: <span class="font-medium">{auffaellig.unbekannt.join(", ")}</span></p>
            {/if}
            {#if auffaellig.neu.length}
                <p>
                    Diese Kürzel gab es im Kollegium noch nicht, jetzt stehen sie dort ohne E-Mail-Adresse:
                    <span class="font-medium">{auffaellig.neu.join(", ")}</span>. Was ein Tippfehler war, löschen Sie unter
                    <a href="/dashboard/einstellungen?bereich=lehrer" class="text-primary underline">Einstellungen → Lehrkräfte</a>.
                </p>
            {/if}
        </div>
    {:else}
        <div class="flex flex-wrap items-center gap-3">
            <Button variant="outlined" onclick={() => eingabe.click()} disabled={ablauf.arbeitet}>Datei auswählen</Button>
            <span class="min-w-0 text-sm text-on-surface-variant wrap-anywhere">{datei?.name ?? "Keine Datei gewählt"}</span>
        </div>
    {/if}
    {#snippet aktionen()}
        {#if auffaellig}
            <Button variant="text" onclick={onclose}>Fertig</Button>
        {:else}
            <Button variant="text" onclick={onclose} disabled={ablauf.arbeitet}>Abbrechen</Button>
            <Button variant="text" onclick={importieren} disabled={ablauf.arbeitet || !datei}>Importieren</Button>
        {/if}
    {/snippet}
</Dialog>
