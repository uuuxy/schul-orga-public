<!-- Abteilungen.svelte – Zweige (wer für welche Klassen die Zweigleitung ist) und Stellen (an
     Anträgen beteiligt), je mit Person und Vertretung. Ein Tipp auf eine Zeile öffnet den Dialog. -->
<script lang="ts">
    import { einstellungenApi } from "#lib/api/einstellungen.ts";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import type { Department } from "#lib/models/api.gen.ts";
    import { bestaetigen } from "#lib/state/bestaetigenState.svelte.ts";
    import type { Einstellungen } from "#lib/state/einstellungen.svelte.ts";
    import AbteilungBearbeiten from "./AbteilungBearbeiten.svelte";

    let { daten }: { daten: Einstellungen } = $props();

    let offen = $state.raw<Department | null>(null);

    const gruppen = $derived([
        { titel: "Zweige", hinweis: "Wer für welche Klassen die Zweigleitung ist.", liste: daten.abteilungen.filter((d) => d.art === "zweig") },
        { titel: "Stellen", hinweis: "Sie werden an Anträgen beteiligt, nach den Regeln der Kategorie oder von der Schulleitung.", liste: daten.abteilungen.filter((d) => d.art !== "zweig") },
    ]);

    function zeile(d: Department): string {
        const teile = [d.manager_email || "Keine Adresse", d.vertretung_email && `Vertretung ${d.vertretung_email}`, d.zur_kenntnis && "zur Kenntnis"];
        return teile.filter(Boolean).join(" · ");
    }

    const speichern = (d: Department) => daten.aendern(() => einstellungenApi.speichereAbteilung(d), `${d.name} gespeichert.`);

    async function loeschen(d: Department): Promise<void> {
        const ja = await bestaetigen({
            titel: `${d.name} löschen?`,
            text: "Neue Anträge gehen dann nicht mehr dorthin. Was die Stelle schon beantwortet hat, bleibt stehen.",
            bestaetigen: "Löschen",
        });
        if (ja && (await daten.aendern(() => einstellungenApi.loescheAbteilung(d.id), `${d.name} gelöscht.`))) offen = null;
    }
</script>

<div class="flex flex-col gap-8">
    {#each gruppen as gruppe (gruppe.titel)}
        <Liste titel={gruppe.titel} hinweis={gruppe.hinweis}>
            {#each gruppe.liste as d (d.id)}
                <ListenZeile titel={d.name} text={zeile(d)} textFehler={!d.manager_email} label="{d.name} bearbeiten" onclick={() => (offen = d)}>
                    {#snippet hinten()}<Icon name="edit" groesse={24} class="text-on-surface-variant" />{/snippet}
                </ListenZeile>
            {/each}
        </Liste>
    {/each}
</div>

{#if offen}
    {const abteilung = $derived(offen)}
    <AbteilungBearbeiten
        {abteilung}
        onspeichern={speichern}
        onloeschen={abteilung.art === "zweig" ? undefined : () => void loeschen(abteilung)}
        onclose={() => (offen = null)}
    />
{/if}
