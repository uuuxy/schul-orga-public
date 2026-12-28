<!-- /mein-unterricht – was eine Lehrkraft im jüngsten veröffentlichten Schuljahr unterrichtet: je
     Klasse und Fach die Stunden, dazu Summe und Soll. Vor der Veröffentlichung steht hier nichts, danach
     von selbst. -->
<script lang="ts">
    import { onMount } from "svelte";
    import { fehlertext } from "#lib/api/errors.ts";
    import { neuLadenBei } from "#lib/api/live.svelte.ts";
    import { planung } from "#lib/api/planung.ts";
    import MeineSeite from "#lib/components/shell/MeineSeite.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import type { MeinUnterricht } from "#lib/models/api.gen.ts";

    let mein = $state.raw<MeinUnterricht | null>(null);
    let fehler = $state<string | null>(null);

    async function laden() {
        fehler = null;
        try {
            mein = await planung.meinUnterricht();
        } catch (e) {
            fehler = fehlertext(e, "Ihr Unterricht konnte nicht geladen werden.");
        }
    }
    onMount(() => {
        void laden();
        return neuLadenBei("planungsstand", laden);
    });

    const stunden = (n: number) => n.toLocaleString("de-DE", { maximumFractionDigits: 1 });
    const summe = $derived(
        mein ? `${stunden(mein.summe)}${mein.soll === null ? "" : ` von ${stunden(mein.soll)}`} Stunden in der Woche` : ""
    );
</script>

<MeineSeite titel="Mein Unterricht" untertitel={mein?.school_year ? `Schuljahr ${mein.school_year}` : undefined}>
    {#if !mein}
        <Ladezustand laedt={!fehler} {fehler} onerneut={laden} />
    {:else}
        <div class="rounded-2xl bg-surface-container-lowest p-4 sm:p-6">
            {#if !mein.school_year}
                <Leerzustand icon="schedule" titel="Die Planung ist noch nicht veröffentlicht" hinweis="Sobald die Schulleitung sie veröffentlicht, stehen hier Ihre Klassen." />
            {:else if mein.unterricht.length === 0}
                <Leerzustand icon="school" titel="Für Sie ist in {mein.school_year} kein Unterricht eingetragen" hinweis="Wenn das nicht stimmt, wenden Sie sich an die Schulleitung." />
            {:else}
                <Liste titel="Klassen und Fächer" hinweis={summe}>
                    {#each mein.unterricht as u (`${u.klasse}-${u.fach}`)}
                        <ListenZeile titel="{u.klasse} · {u.fach}">
                            {#snippet hinten()}<span class="shrink-0 text-sm text-on-surface-variant">{stunden(u.stunden)} {u.stunden === 1 ? "Stunde" : "Stunden"}</span>{/snippet}
                        </ListenZeile>
                    {/each}
                </Liste>
            {/if}
        </div>
    {/if}
</MeineSeite>
