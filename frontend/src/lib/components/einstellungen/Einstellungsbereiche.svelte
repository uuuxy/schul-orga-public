<!--
    Einstellungsbereiche.svelte – die Einstellungen als M3-Layout „Liste und Detail“.

    Ab mittlerer Breite stehen die Liste der Bereiche und der gewählte Bereich nebeneinander.
    Auf dem Handy ist es wie in den Einstellungen der Google-Apps: erst die Liste, ein Tipp
    öffnet den Bereich mit Zurück-Pfeil. Der Bereich steht in der Adresse (?bereich=…), so führt
    auch die Zurück-Taste des Handys vom Bereich zur Liste, und ein Bereich lässt sich verlinken.
-->
<script lang="ts">
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import { Einstellungen } from "#lib/state/einstellungen.svelte.ts";
    import Abteilungen from "./Abteilungen.svelte";
    import Kategorien from "./Kategorien.svelte";
    import Lehrkraefte from "./Lehrkraefte.svelte";
    import Rollen from "./Rollen.svelte";

    const daten = new Einstellungen();

    const bereiche = [
        { id: "lehrer", label: "Lehrkräfte", beschreibung: "Wer hier steht, kann sich anmelden, Einsatzwünsche eintragen und kommt in der Planung vor.", icon: "school" },
        { id: "rollen", label: "Rollen & Rechte", beschreibung: "Mitarbeiter sehen und entscheiden alle Anträge. Administratoren planen außerdem den Unterricht und verwalten die Einstellungen.", icon: "shield_person" },
        { id: "abteilungen", label: "Abteilungen", beschreibung: "Wer für einen Zweig oder eine Stelle antwortet, und wer die Person vertritt.", icon: "account_tree" },
        { id: "kategorien", label: "Kategorien", beschreibung: "Die Farbe gilt im Kalender. Schultermine kommen in den Kalender-Export und unter „Termine nach Zweig“. Die Stellen werden bei jedem Antrag der Kategorie angefragt.", icon: "category" },
    ] as const;

    // Ohne ?bereich zeigt das Handy die Liste, der Desktop den ersten Bereich daneben.
    const gewaehlt = $derived(bereiche.find((b) => b.id === page.url.searchParams.get("bereich")));
    const aktiv = $derived(gewaehlt ?? bereiche[0]);

    function oeffne(id: string) {
        void goto(`?bereich=${id}`, { reset: false });
    }

    function zurueck() {
        void goto(page.url.pathname, { reset: false });
    }

    onMount(daten.laden);
</script>

<!-- Wie die Anträge: Liste und Bereich auf derselben Fläche, getrennt durch eine Linie; die
     Abschnitte eines Bereichs stehen ohne Karte darum (Liste.svelte). -->
<div class="flex h-full w-full">
    <nav
        aria-label="Bereiche der Einstellungen"
        class="w-64 shrink-0 overflow-y-auto border-r border-outline-variant/40 px-3 py-6 {gewaehlt ? 'max-md:hidden' : 'max-md:w-full max-md:border-r-0'}"
    >
        <h2 class="mb-2 px-4 text-sm font-medium text-on-surface-variant">Einstellungen</h2>
        <ul class="space-y-0.5">
            {#each bereiche as bereich (bereich.id)}
                {const istAktiv = $derived(aktiv.id === bereich.id)}
                <li>
                    <button
                        type="button"
                        onclick={() => oeffne(bereich.id)}
                        aria-current={istAktiv ? "page" : undefined}
                        class="flex w-full items-center gap-3 rounded-full px-4 py-3 text-sm text-on-surface-variant transition-colors duration-100 max-md:py-4
                            {istAktiv ? 'md:bg-secondary-container md:font-medium md:text-on-secondary-container' : 'hover:bg-surface-container-low hover:text-on-surface'}"
                    >
                        <Icon name={bereich.icon} />
                        <span class="flex-1 text-left">{bereich.label}</span>
                        <Icon name="chevron_right" class="md:hidden" />
                    </button>
                </li>
            {/each}
        </ul>
    </nav>

    <section class="min-w-0 flex-1 overflow-y-auto p-8 max-md:p-4 {gewaehlt ? '' : 'max-md:hidden'}">
        <div class="max-w-3xl">
            <header class="mb-8 flex items-start gap-2">
                <Button variant="icon" class="-ml-2 md:hidden" aria-label="Zurück zu den Einstellungen" onclick={zurueck}>
                    <Icon name="arrow_back" groesse={24} />
                </Button>
                <div>
                    <h1 class="text-2xl text-on-surface">{aktiv.label}</h1>
                    <p class="mt-1 text-sm text-on-surface-variant">{aktiv.beschreibung}</p>
                </div>
            </header>

            {#if !daten.geladen || daten.fehler}
                <Ladezustand laedt={!daten.fehler} fehler={daten.fehler} onerneut={daten.laden} />
            {:else if aktiv.id === "lehrer"}
                <Lehrkraefte {daten} />
            {:else if aktiv.id === "rollen"}
                <Rollen {daten} />
            {:else if aktiv.id === "abteilungen"}
                <Abteilungen {daten} />
            {:else}
                <Kategorien {daten} />
            {/if}
        </div>
    </section>
</div>
