<!-- Filterleiste.svelte – Suche und Filter der Antragsliste in einer Zeile, wie in Google Drive:
     jeder Filter ein Chip, der zeigt, was gewählt ist. Am Handy steht die Suche darüber, und die
     Chips lassen sich zur Seite schieben. Sind Anträge angekreuzt, stehen an ihrer Stelle die
     Aktionen. -->
<script lang="ts">
    import Suchfeld from "#lib/components/ui/Suchfeld.svelte";
    import FilterAuswahl from "#lib/components/ui/FilterAuswahl.svelte";
    import Auswahlleiste from "./Auswahlleiste.svelte";
    import ZeitraumDialog from "./ZeitraumDialog.svelte";
    import { antragsliste as liste } from "#lib/state/antragsliste.svelte.ts";
    import { kategorien } from "#lib/state/kategorien.svelte.ts";
    import { ALLE, SORTIERUNGEN, WAEHLEN, kategorieOptionen, statusOptionen, zeitraumOptionen, type Antragsfilter, type Zeitraumwahl } from "./filter";

    /** ongeaendert: nach einer Aktion mit den angekreuzten Anträgen. */
    let { ongeaendert }: { ongeaendert: () => void } = $props();

    let waehleZeitraum = $state(false);

    /** Verbindet einen Chip mit seinem Feld im Filter. */
    const feld = <K extends keyof Antragsfilter>(name: K) => ({
        get: () => liste.filter[name],
        set: (wert: Antragsfilter[K]) => liste.filtern({ [name]: wert }),
    });
    const suche = feld("suche");
    const status = feld("status");
    const kategorie = feld("kategorie");
    const sortierung = feld("sortierung");
    /** „Zeitraum wählen …“ ist kein Zeitraum, sondern öffnet den Dialog. */
    const zeitraum = {
        get: () => liste.filter.zeitraum as Zeitraumwahl,
        set: (wert: Zeitraumwahl) => {
            if (wert === WAEHLEN) waehleZeitraum = true;
            else liste.filtern({ zeitraum: wert });
        },
    };
</script>

<div class="flex flex-col gap-x-4 gap-y-1 sm:flex-row sm:flex-wrap sm:items-center">
    <Suchfeld bind:value={suche.get, suche.set} label="Anträge durchsuchen" platzhalter="Kürzel, Klasse, Titel …" class="sm:w-72" />
    {#if liste.ausgewaehlte.length > 0}
        <Auswahlleiste {ongeaendert} />
    {:else}
        <!-- Der Innenabstand lässt den 48 px hohen Tippflächen der Chips Platz. -->
        <div class="-mx-4 flex min-w-0 gap-2 overflow-x-auto px-4 py-2 [scrollbar-width:none] md:-mx-0 md:px-0">
            <FilterAuswahl label="Status" bind:value={status.get, status.set} optionen={statusOptionen(liste.zahlen)} alle={ALLE} />
            <FilterAuswahl label="Antragsart" bind:value={kategorie.get, kategorie.set} optionen={kategorieOptionen(kategorien.liste)} alle="" />
            <FilterAuswahl label="Zeitraum" bind:value={zeitraum.get, zeitraum.set} optionen={zeitraumOptionen(liste.filter)} alle="jeder" />
            <FilterAuswahl label="Reihenfolge" bind:value={sortierung.get, sortierung.set} optionen={SORTIERUNGEN} />
        </div>
    {/if}
</div>

{#if waehleZeitraum}
    <ZeitraumDialog
        von={liste.filter.von}
        bis={liste.filter.bis}
        onclose={() => (waehleZeitraum = false)}
        onwahl={(von, bis) => {
            waehleZeitraum = false;
            liste.filtern(von || bis ? { zeitraum: "eigener", von, bis } : { zeitraum: "jeder", von, bis });
        }}
    />
{/if}
