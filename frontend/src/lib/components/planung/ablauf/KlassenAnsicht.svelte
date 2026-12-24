<!-- KlassenAnsicht.svelte – die Klassen eines Schuljahres, je Jahrgang und Zweig eine Zeile, und
     darunter die Kurse der Oberstufe, je Jahrgang eine. Ein leeres Schuljahr fängt mit den Klassen
     des Vorjahres oder der Vorlage der Schule an. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import PageHeader from "#lib/components/shell/PageHeader.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import type { Klassengruppe, Kursjahrgang } from "#lib/models/api.gen.ts";
    import { uiState } from "#lib/state/uiState.svelte.ts";
    import { jahrgangName } from "../zweige";
    import { planungsAdresse } from "./adresse";
    import { anzahl, gruppenName, kursanzahl, kursText } from "./ablaufTexte";
    import FortschreibenDialog from "./FortschreibenDialog.svelte";
    import KlassenDialog from "./KlassenDialog.svelte";
    import KurseDialog from "./KurseDialog.svelte";
    import { useJahresstand } from "./useJahresstand.svelte";

    const klassen = useJahresstand(planung.klassen);
    const jahr = $derived(uiState.schoolYear);
    const summe = $derived(klassen.stand?.gruppen.reduce((n, g) => n + g.klassen.length, 0) ?? 0);

    let bearbeitet = $state.raw<Klassengruppe | "neu" | null>(null);
    let oberstufe = $state.raw<Kursjahrgang | null>(null);
    let fortschreiben = $state(false);

    const vorlage = () => klassen.ausfuehren(() => planung.klassenvorlage(jahr), () => "Klassen aus der Vorlage angelegt.");
</script>

<PageHeader title="Klassen und Kurse {jahr}" zurueck={{ href: planungsAdresse(jahr), label: "Zurück zur Planung" }} />

{#snippet zahl(n: number)}<span class="shrink-0 text-sm tabular-nums text-on-surface-variant">{n}</span>{/snippet}

{#snippet nochKeine(vorjahr: string, klassenImVorjahr: number)}
    <Leerzustand
        icon="groups"
        titel="{jahr} hat noch keine Klassen"
        hinweis={klassenImVorjahr > 0
            ? `Übernehmen Sie die ${anzahl(klassenImVorjahr, "Klasse", "Klassen")} aus ${vorjahr}, jede eine Stufe höher, oder beginnen Sie mit der Vorlage.`
            : "Beginnen Sie mit der Vorlage der Schule und passen Sie die Zahlen danach an."}
    >
        <div class="flex flex-wrap justify-center gap-2 pt-2">
            {#if klassenImVorjahr > 0}
                <Button variant="tonal" disabled={klassen.arbeitet} onclick={() => (fortschreiben = true)}>Aus {vorjahr} fortschreiben</Button>
            {/if}
            <Button variant={klassenImVorjahr > 0 ? "text" : "tonal"} disabled={klassen.arbeitet} onclick={vorlage}>Vorlage übernehmen</Button>
            <Button variant="text" onclick={() => (bearbeitet = "neu")}>Einzeln anlegen</Button>
        </div>
    </Leerzustand>
{/snippet}

<div class="min-h-0 flex-1 overflow-y-auto px-4 py-6 md:px-6">
    {#if klassen.stand}
        <div class="flex max-w-3xl flex-col gap-8">
            {#if summe > 0}
                <Liste titel="Klassen" anzahl={summe} hinweis="Ein Tipp auf eine Zeile ändert die Zahl der Klassen und ihre Stunden.">
                    {#snippet aktion()}
                        <Button variant="tonal" class="text-sm" onclick={() => (bearbeitet = "neu")}><Icon name="add" /> Klassen hinzufügen</Button>
                    {/snippet}
                    {#each klassen.stand.gruppen as gruppe (`${gruppe.jahrgang}${gruppe.zweig}`)}
                        <ListenZeile
                            titel={gruppenName(gruppe)}
                            text={gruppe.klassen.join(", ")}
                            label="{gruppenName(gruppe)}: {anzahl(gruppe.klassen.length, 'Klasse', 'Klassen')} ändern"
                            onclick={() => (bearbeitet = gruppe)}
                        >
                            {#snippet hinten()}{@render zahl(gruppe.klassen.length)}{/snippet}
                        </ListenZeile>
                    {/each}
                </Liste>
            {:else}
                {@render nochKeine(klassen.stand.vorjahr, klassen.stand.vorjahr_klassen)}
            {/if}
            <Liste
                titel="Oberstufe"
                anzahl={klassen.stand.oberstufe.reduce((n, j) => n + kursanzahl(j), 0)}
                hinweis="Hier gibt es Kurse statt Klassen. Ein Tipp auf eine Zeile ändert, wie viele es in jedem Fach sind."
            >
                {#each klassen.stand.oberstufe as j (j.jahrgang)}
                    <ListenZeile
                        titel={jahrgangName(j.jahrgang)}
                        text={kursText(j)}
                        label="{jahrgangName(j.jahrgang)}: {anzahl(kursanzahl(j), 'Kurs', 'Kurse')} ändern"
                        onclick={() => (oberstufe = j)}
                    >
                        {#snippet hinten()}{@render zahl(kursanzahl(j))}{/snippet}
                    </ListenZeile>
                {/each}
            </Liste>
        </div>
    {:else}
        <Ladezustand laedt={!klassen.fehler} fehler={klassen.fehler} onerneut={klassen.laden} />
    {/if}
</div>

{#if bearbeitet}
    <KlassenDialog
        {jahr}
        gruppe={bearbeitet === "neu" ? undefined : bearbeitet}
        gruppen={klassen.stand?.gruppen ?? []}
        onfertig={klassen.laden}
        onclose={() => (bearbeitet = null)}
    />
{:else if oberstufe}
    <KurseDialog {jahr} kursjahrgang={oberstufe} onfertig={klassen.laden} onclose={() => (oberstufe = null)} />
{:else if fortschreiben && klassen.stand}
    <FortschreibenDialog von={klassen.stand.vorjahr} nach={jahr} neueKlassen ablauf={klassen} onclose={() => (fortschreiben = false)} />
{/if}
