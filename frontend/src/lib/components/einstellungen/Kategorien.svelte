<!-- Kategorien.svelte – die Antragskategorien: Farbe, Name, ob ihre Anträge Schultermine sind, und
     die Stellen, die von Anfang an beteiligt sind. Ein Tipp auf eine Zeile öffnet den Dialog zum
     Bearbeiten und Löschen, „Kategorie hinzufügen“ denselben Dialog leer. -->
<script lang="ts">
    import { einstellungenApi, type Kategoriewerte } from "#lib/api/einstellungen.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import type { Category } from "#lib/models/api.gen.ts";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import type { Einstellungen } from "#lib/state/einstellungen.svelte.ts";
    import KategorieBearbeiten from "./KategorieBearbeiten.svelte";

    let { daten }: { daten: Einstellungen } = $props();

    let offen = $state.raw<Category | "neu" | null>(null);

    const stellen = $derived(daten.abteilungen.filter((d) => d.art !== "zweig"));

    /** Zweite Zeile: „Schultermin“ und die Stellen, die von Anfang an beteiligt sind. */
    function zeile(k: Category): string | undefined {
        const vonAnfangAn = stellen.filter((s) => k.stellen?.includes(s.id)).map((s) => s.name).join(", ");
        return [k.schultermin && "Schultermin", vonAnfangAn && `Von Anfang an: ${vonAnfangAn}`].filter(Boolean).join(" · ") || undefined;
    }

    const speichern = (werte: Kategoriewerte, id?: number) =>
        id === undefined
            ? daten.aendern(() => einstellungenApi.legeKategorieAn(werte), `Kategorie „${werte.name}“ angelegt.`)
            : daten.aendern(() => einstellungenApi.aendereKategorie(id, werte), `Kategorie „${werte.name}“ gespeichert.`);

    async function loeschen(k: Category): Promise<void> {
        const ja = await bestaetigen({ titel: `Kategorie „${k.name}“ löschen?`, text: "Gestellte Anträge bleiben, wie sie sind.", bestaetigen: "Löschen" });
        if (ja && (await daten.aendern(() => einstellungenApi.loescheKategorie(k.id), `Kategorie „${k.name}“ gelöscht.`))) offen = null;
    }
</script>

<Liste
    titel="Kategorien"
    titelVersteckt
    leer={daten.kategorien.length ? undefined : "Noch keine Kategorien."}
>
    {#snippet aktion()}
        <Button variant="tonal" onclick={() => (offen = "neu")}>
            <Icon name="add" />
            Kategorie hinzufügen
        </Button>
    {/snippet}
    {#each daten.kategorien as k (k.id)}
        <ListenZeile titel={k.name} text={zeile(k)} label="{k.name} bearbeiten" onclick={() => (offen = k)}>
            {#snippet vorne()}
                <span class="flex h-6 w-6 shrink-0 items-center justify-center" aria-hidden="true">
                    <span class="h-4 w-4 rounded-full" style="background-color: {k.color}"></span>
                </span>
            {/snippet}
            {#snippet hinten()}<Icon name="edit" groesse={24} class="text-on-surface-variant" />{/snippet}
        </ListenZeile>
    {/each}
</Liste>

{#if offen}
    {const kategorie = $derived(offen === "neu" ? undefined : offen)}
    <KategorieBearbeiten
        {kategorie}
        {stellen}
        onspeichern={(werte) => speichern(werte, kategorie?.id)}
        onloeschen={kategorie && !kategorie.eigenes_formular ? () => void loeschen(kategorie) : undefined}
        onclose={() => (offen = null)}
    />
{/if}
