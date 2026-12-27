<!-- DigitalerAntrag.svelte – das Antragsformular: zum Stellen mit art, zum Bearbeiten mit vorlage
     (Schritt 8: dasselbe Formular). Was fehlt, meldet jedes Feld selbst, alle auf einmal
     (feldpruefung, deshalb novalidate). Wer die Seite verlässt, bevor er abgeschickt ist, wird gefragt. -->
<script lang="ts">
    import { onDestroy, untrack } from "svelte";
    import AehnlicheAntraege from "#lib/components/form/AehnlicheAntraege.svelte";
    import AnhaengeFeld from "#lib/components/form/AnhaengeFeld.svelte";
    import ArtFormular from "#lib/components/form/ArtFormular.svelte";
    import FormSuccess from "#lib/components/form/FormSuccess.svelte";
    import PrintSignatures from "#lib/components/form/PrintSignatures.svelte";
    import MeineSeite, { type Zurueck } from "#lib/components/shell/MeineSeite.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Hinweis from "#lib/components/ui/Hinweis.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { AehnlicheAntraege as Aehnliche } from "#lib/logic/aehnlicheAntraege.svelte.ts";
    import { AntragSenden } from "#lib/logic/antragSenden.svelte.ts";
    import { AntragsLogik } from "#lib/logic/antragsLogik.svelte.ts";
    import type { AntragFormular } from "#lib/models/task.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";
    import { vorDemVerlassenFragen } from "#lib/utils/verlassen.ts";

    interface Props {
        art: string;
        /** Bearbeiten: der gespeicherte Antrag, mit dem das Formular beginnt. */
        vorlage?: AntragFormular;
        zurueck: Zurueck;
        /** Bearbeiten: nach dem Speichern. */
        ongespeichert?: () => void;
    }

    let { art, vorlage, zurueck, ongespeichert }: Props = $props();

    const form = untrack(() => new AntragsLogik(art, vorlage));
    const aehnliche = new Aehnliche(form);
    const anfang = form.stand;
    let gesendet = $state(false);

    const senden = new AntragSenden(form, () => {
        gesendet = true;
        if (ongespeichert) ongespeichert();
        else scrollTo({ top: 0 });
    });

    vorDemVerlassenFragen(
        () => !gesendet && form.stand !== anfang,
        untrack(() => vorlage)
            ? { titel: "Änderungen verwerfen?", text: "Sie sind noch nicht gespeichert." }
            : { titel: "Antrag verwerfen?", text: "Er ist noch nicht abgeschickt." },
    );

    const person = $derived(vorlage ? [vorlage.requestor_email, vorlage.teacher_code] : [authState.email, authState.kuerzel]);
    const untertitel = $derived(`${vorlage ? `${art}, ` : ""}Antrag von ${person[0]}${person[1] ? ` (${person[1]})` : ""}`);

    onDestroy(() => {
        aehnliche.beenden();
        senden.beenden();
    });
</script>

<svelte:window ononline={senden.weiter} />

{#if gesendet && !vorlage}
    <FormSuccess />
{:else}
    <MeineSeite titel={vorlage ? "Antrag bearbeiten" : art} {untertitel} {zurueck}>
        <form novalidate class="space-y-4" onchange={aehnliche.suchen} onsubmit={wennVollstaendig(senden.absenden)}>
            <ArtFormular {form} />
            <AnhaengeFeld {form} />
            <AehnlicheAntraege antraege={aehnliche.liste} />
            <PrintSignatures />
            {#if senden.inzwischen}
                <Hinweis>
                    Noch nicht gespeichert: Jemand anderes hat den Antrag inzwischen geändert{senden.inzwischen.length ? ` (${senden.inzwischen.join(", ")})` : ""}.
                    Das steht jetzt auch hier, Ihre eigenen Eingaben sind geblieben. Passt alles zusammen, speichern Sie bitte noch einmal.
                </Hinweis>
            {/if}
            {#if senden.wartet}
                <Hinweis icon="cloud_off" rolle="status">
                    {vorlage ? "Die Änderungen sind noch nicht gespeichert" : "Der Antrag ist noch nicht abgeschickt"}: Gerade fehlt die
                    Verbindung. Sobald sie wieder da ist, geht es von selbst weiter. Bitte lassen Sie diese Seite so lange offen.
                </Hinweis>
            {/if}
            <div class="no-print flex flex-wrap items-center justify-end gap-2 pt-4">
                <Button variant="text" class="inline-flex items-center gap-2 max-sm:hidden" onclick={() => print()}>
                    <Icon name="print" /> Drucken
                </Button>
                <Button type="submit" class="max-sm:w-full" disabled={senden.laeuft}>
                    {senden.laeuft ? "Wird gesendet …" : vorlage ? "Änderungen speichern" : "Antrag abschicken"}
                </Button>
            </div>
        </form>
    </MeineSeite>
{/if}
