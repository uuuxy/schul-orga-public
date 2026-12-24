<!-- Lehrkraefte.svelte – das Kollegium: wer zu welchem Kürzel gehört. Ein Tipp auf eine Zeile öffnet
     den Dialog zum Bearbeiten und Entfernen, „Lehrkraft hinzufügen“ denselben Dialog leer,
     „Importieren“ den Abgleich mit einer Liste, wie in Google Kontakte. -->
<script lang="ts">
    import { einstellungenApi, type Lehrkraftwerte } from "#lib/api/einstellungen.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import Suchfeld from "#lib/components/ui/Suchfeld.svelte";
    import type { Lehrkraft } from "#lib/models/api.gen.ts";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import type { Einstellungen } from "#lib/state/einstellungen.svelte.ts";
    import { lehrkraftName, passtZu } from "#lib/utils/lehrkraft.ts";
    import LehrkraefteImport from "./LehrkraefteImport.svelte";
    import LehrkraftBearbeiten from "./LehrkraftBearbeiten.svelte";

    let { daten }: { daten: Einstellungen } = $props();

    let suche = $state("");
    let offen = $state.raw<Lehrkraft | "neu" | "import" | null>(null);
    const schliessen = () => (offen = null);

    const treffer = $derived(daten.lehrkraefte.filter((l) => passtZu(l, suche)));
    const leer = $derived(daten.lehrkraefte.length ? `Niemand passt zu „${suche.trim()}“.` : "Noch niemand eingetragen.");

    const speichern = (l: Lehrkraftwerte) => daten.aendern(() => einstellungenApi.speichereLehrkraft(l), `${l.kuerzel} gespeichert.`);

    async function entfernen(l: Lehrkraft): Promise<void> {
        const ja = await bestaetigen({
            titel: `${[l.kuerzel, lehrkraftName(l)].filter(Boolean).join(", ")} entfernen?`,
            text: "Anmelden geht dann nur noch mit einer Rolle oder Abteilung. Wünsche und Zuteilungen fallen aus der Planung. Innerhalb eines Jahres mit derselben Adresse wieder eingetragen, ist alles wieder da.",
            bestaetigen: "Entfernen",
        });
        if (ja && (await daten.aendern(() => einstellungenApi.entferneLehrkraft(l.id), `${l.kuerzel} entfernt.`))) schliessen();
    }
</script>

<Liste
    titel="Kollegium"
    anzahl={daten.lehrkraefte.length}
    leer={treffer.length ? undefined : leer}
>
    {#snippet aktion()}
        <div class="flex flex-wrap gap-2">
            <Button variant="text" class="flex items-center gap-2" onclick={() => (offen = "import")}>
                <Icon name="upload_file" />
                Importieren
            </Button>
            <Button variant="tonal" onclick={() => (offen = "neu")}>
                <Icon name="person_add" />
                Lehrkraft hinzufügen
            </Button>
        </div>
        {#if daten.lehrkraefte.length}
            <Suchfeld bind:value={suche} label="Lehrkraft suchen" platzhalter="Kürzel, Name oder Adresse" class="w-full" />
        {/if}
    {/snippet}
    {#each treffer as l (l.id)}
        {const name = $derived(lehrkraftName(l))}
        <ListenZeile
            titel={name || l.email || l.kuerzel}
            text={l.email ? name && l.email : "Noch ohne E-Mail-Adresse, aus dem Import der Fächer"}
            textFehler={!l.email}
            label="{[l.kuerzel, name].filter(Boolean).join(', ')} bearbeiten"
            onclick={() => (offen = l)}
        >
            {#snippet vorne()}<span class="min-w-14 shrink-0 text-base font-medium text-on-surface">{l.kuerzel}</span>{/snippet}
            {#snippet hinten()}<Icon name="edit" groesse={24} class="text-on-surface-variant" />{/snippet}
        </ListenZeile>
    {/each}
</Liste>

{#if offen === "import"}
    <LehrkraefteImport {daten} onclose={schliessen} />
{:else if offen}
    {const lehrkraft = $derived(offen === "neu" ? undefined : offen)}
    <LehrkraftBearbeiten {lehrkraft} onspeichern={speichern} onentfernen={lehrkraft && (() => void entfernen(lehrkraft))} onclose={schliessen} />
{/if}
