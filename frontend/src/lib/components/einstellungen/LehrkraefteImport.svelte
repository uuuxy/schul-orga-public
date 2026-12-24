<!-- LehrkraefteImport.svelte – das Kollegium aus einer Datei: hochladen, die Änderungen ansehen,
     dann übernehmen. Wer in der Liste fehlt, wird entfernt. -->
<script lang="ts">
    import { einstellungenApi } from "#lib/api/einstellungen.ts";
    import { fehlertext } from "#lib/api/errors.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import type { GeaenderteLehrkraft, Kollegiumsimport } from "#lib/models/api.gen.ts";
    import type { Einstellungen } from "#lib/state/einstellungen.svelte.ts";
    import { toastState } from "#lib/state/toastState.svelte.ts";
    import { lehrkraftName } from "#lib/utils/lehrkraft.ts";

    let { daten, onclose }: { daten: Einstellungen; onclose: () => void } = $props();

    let eingabe: HTMLInputElement;
    let datei = $state.raw<File | null>(null);
    let vorschau = $state.raw<Kollegiumsimport | null>(null);
    let laeuft = $state(false);

    const aenderungen = $derived(vorschau ? vorschau.neu.length + vorschau.geaendert.length + vorschau.entfernt.length : 0);
    const zusammenfassung = (v: Kollegiumsimport) =>
        [`${v.neu.length} neu`, `${v.geaendert.length} geändert`, `${v.entfernt.length} entfernt`, `${v.unveraendert} unverändert`].join(" · ");

    async function ansehen(): Promise<void> {
        if (!datei) return;
        laeuft = true;
        try {
            vorschau = await einstellungenApi.vergleicheKollegium(datei);
        } catch (e) {
            toastState.addToast(fehlertext(e, "Die Liste konnte nicht gelesen werden."), "error");
        } finally {
            laeuft = false;
        }
    }

    async function uebernehmen(): Promise<void> {
        const liste = datei;
        if (!liste || !vorschau) return;
        laeuft = true;
        const ok = await daten.aendern(() => einstellungenApi.importiereKollegium(liste), `Kollegium übernommen: ${zusammenfassung(vorschau)}.`);
        laeuft = false;
        if (ok) onclose();
    }
</script>

{#snippet gruppe(titel: string, liste: GeaenderteLehrkraft[], ton = "text-on-surface")}
    {#if liste.length}
        <section aria-label={titel} class="text-sm">
            <h3 class="font-medium {ton}">{titel}</h3>
            <ul class="mt-1 text-on-surface-variant">
                {#each liste as l (l.email)}
                    <li class="wrap-anywhere">
                        <span class="font-medium text-on-surface">{l.kuerzel}</span>
                        {[l.kuerzel_bisher && `bisher ${l.kuerzel_bisher}`, lehrkraftName(l), l.email].filter(Boolean).join(" · ")}
                    </li>
                {/each}
            </ul>
        </section>
    {/if}
{/snippet}

<Dialog
    titel="Lehrkräfte importieren"
    text="CSV, XLSX oder VCF (Export aus Roundcube) mit den Spalten Kürzel und E-Mail, auf Wunsch auch Vorname und Nachname. Die Liste ersetzt das Kollegium: Wer darin fehlt, wird entfernt und kann sich nicht mehr anmelden."
    {onclose}
    breit
>
    <input
        bind:this={eingabe}
        type="file"
        accept=".csv,.xlsx,.vcf,.vcard"
        class="hidden"
        aria-label="Liste der Lehrkräfte"
        onchange={() => { datei = eingabe.files?.[0] ?? null; vorschau = null; }}
    />
    {#if !vorschau}
        <div class="flex flex-wrap items-center gap-3">
            <Button variant="outlined" onclick={() => eingabe.click()} disabled={laeuft}>Datei auswählen</Button>
            <span class="min-w-0 text-sm text-on-surface-variant wrap-anywhere">{datei?.name ?? "Keine Datei gewählt"}</span>
        </div>
    {:else}
        <p class="text-sm text-on-surface">
            <span class="font-medium">{datei?.name}:</span>
            {aenderungen ? zusammenfassung(vorschau) : "Keine Änderungen."}
            {#if vorschau.ausgelassen}
                <span class="block text-on-surface-variant">
                    {vorschau.ausgelassen === 1 ? "Eine Zeile ohne Kürzel oder Adresse bleibt" : `${vorschau.ausgelassen} Zeilen ohne Kürzel oder Adresse bleiben`} außen vor.
                </span>
            {/if}
        </p>
        {@render gruppe("Werden entfernt", vorschau.entfernt, "text-error")}
        {@render gruppe("Werden geändert", vorschau.geaendert)}
        {@render gruppe("Kommen dazu", vorschau.neu)}
    {/if}
    {#snippet aktionen()}
        {#if vorschau}
            <Button variant="text" class="mr-auto" onclick={() => (vorschau = null)} disabled={laeuft}>Zurück</Button>
        {/if}
        <Button variant="text" onclick={onclose} disabled={laeuft}>Abbrechen</Button>
        {#if vorschau}
            <Button variant="text" onclick={uebernehmen} disabled={laeuft || !aenderungen}>Übernehmen</Button>
        {:else}
            <Button variant="text" onclick={ansehen} disabled={laeuft || !datei}>Vorschau</Button>
        {/if}
    {/snippet}
</Dialog>
