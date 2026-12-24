<!-- VorschlagsListe.svelte – was der automatische Vorschlag zuteilt oder was er offen lässt und warum,
     je Fach eine Zeile mit den Klassen. Zeigt, was der Filter des Cockpits zeigt. -->
<script lang="ts">
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import ListenZeile from "#lib/components/ui/ListenZeile.svelte";
    import type { Class, Subject, Vorschlag } from "#lib/models/api.gen.ts";
    import { alsZellen, jeFach, type Vorschlagsansicht } from "./vorschlag";

    interface Props {
        vorschlag: Vorschlag;
        ansicht: Exclude<Vorschlagsansicht, "matrix">;
        klassen: Class[];
        faecher: Subject[];
    }

    let { vorschlag, ansicht, klassen, faecher }: Props = $props();

    const alle = $derived(
        ansicht === "zuteilungen"
            ? [{ titel: "Zuteilungen", hinweis: "Diese Lehrkräfte bekommen das Fach, sobald Sie übernehmen.", zellen: alsZellen(vorschlag.zuteilungen) }]
            : [
                  { titel: "Konflikte", hinweis: "Mehrere wünschen es sich gleich stark. Sie entscheiden.", zellen: vorschlag.konflikte },
                  { titel: "Über dem Deputat", hinweis: "Wer es sich wünscht, hat seine Stunden schon.", zellen: vorschlag.voll },
                  { titel: "Lücken", hinweis: "Niemand wünscht es sich.", zellen: vorschlag.luecken },
              ],
    );
    const listen = $derived(alle.map((l) => ({ ...l, zeilen: jeFach(l.zellen, klassen, faecher) })).filter((l) => l.zeilen.length));
</script>

<div class="h-full overflow-auto p-4">
    {#if listen.length === 0}
        <Leerzustand icon="check_circle" titel={ansicht === "zuteilungen" ? "Keine Zuteilungen in dieser Auswahl" : "Nichts offen in dieser Auswahl"} />
    {:else}
        <div class="max-w-4xl space-y-8">
            {#each listen as { titel, hinweis, zeilen } (titel)}
                <Liste {titel} {hinweis}>
                    {#each zeilen as { fach, text } (fach.id)}
                        <ListenZeile titel={fach.name} {text} />
                    {/each}
                </Liste>
            {/each}
        </div>
    {/if}
</div>
