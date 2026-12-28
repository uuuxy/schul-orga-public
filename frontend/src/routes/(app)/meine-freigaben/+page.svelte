<script lang="ts">
    /**
     * /meine-freigaben – die Anträge, an denen die angemeldete Person als Stelle beteiligt ist
     * (Hausmeister, Technik, Zweigleitung …), vor und nach ihrer Antwort, mit Verlauf (Schritt 8).
     * Antworten geht hier wie über den Link aus der Mail, nur ohne Frist. Die Liste hält
     * persoenlich aktuell, dieselbe, aus der die Navigation ihre Zahl hat.
     */
    import { anmerkungen } from "#lib/api/anmerkungen.ts";
    import { freigaben } from "#lib/api/freigaben.ts";
    import FreigabeKarte from "#lib/components/freigabe/FreigabeKarte.svelte";
    import MeineSeite from "#lib/components/shell/MeineSeite.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import { persoenlich, type Freigabe } from "#lib/state/persoenlich.svelte.ts";
    import { ansteuern } from "#lib/utils/ansteuern.ts";

    const uebrige = $derived(persoenlich.freigaben.filter((a) => !persoenlich.gefragt.includes(a)));
    const fehler = $derived(persoenlich.fehler ? "Ihre Freigaben konnten nicht geladen werden." : null);
</script>

<MeineSeite titel="Meine Freigaben" untertitel="Anträge, zu denen Sie als Stelle gefragt sind. Die Entscheidung trifft die Schulleitung.">
    {#if persoenlich.laedt || fehler}
        <Ladezustand laedt={persoenlich.laedt} {fehler} onerneut={persoenlich.laden} />
    {:else if persoenlich.freigaben.length === 0}
        <div class="rounded-2xl bg-surface-container-lowest">
            <Leerzustand
                icon="approval_delegation"
                titel="Sie sind an keinem Antrag beteiligt."
                hinweis="Fragt die Schulleitung Sie zu einem Antrag, steht er hier."
            />
        </div>
    {:else}
        {@render gruppe("Ihre Antwort ist gefragt", persoenlich.gefragt)}
        {@render gruppe("Beantwortet oder abgeschlossen", uebrige)}
    {/if}
</MeineSeite>

{#snippet gruppe(titel: string, antraege: Freigabe[])}
    {#if antraege.length}
        <h2 class="mt-8 mb-3 text-sm font-semibold text-on-surface-variant first:mt-0">{titel} ({antraege.length})</h2>
        <ul class="space-y-3">
            {#each antraege as antrag (antrag.beteiligung.id)}
                <li aria-label={antrag.title} class="rounded-2xl aria-[current]:ring-2 aria-[current]:ring-primary" {@attach ansteuern(antrag.id)}>
                    <FreigabeKarte
                        {antrag}
                        beteiligung={antrag.beteiligung}
                        zugeklappt={!persoenlich.gefragt.includes(antrag)}
                        antworten={(zustimmung, text) => freigaben.antworten(antrag.id, zustimmung, text)}
                        kommentieren={(text) => anmerkungen.kommentieren(antrag.id, text)}
                        geantwortet={persoenlich.laden}
                    />
                </li>
            {/each}
        </ul>
    {/if}
{/snippet}
