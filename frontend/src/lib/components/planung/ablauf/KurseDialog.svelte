<!-- KurseDialog.svelte – wie viele Kurse jedes Fach in einem Jahrgang der Oberstufe hat, zum
     Durchtippen wie in Google Sheets: Eingabe- und Pfeiltasten wechseln das Feld. Die Stunden sind mit
     dem Üblichen gefüllt und nur auf Wunsch zu ändern. Die Spalten der Matrix (ET1, 12GK1) vergibt
     der Server. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import type { Kursjahrgang, Kurszahl } from "#lib/models/api.gen.ts";
    import { jahrgangName } from "../zweige";
    import { anzahl } from "./ablaufTexte";
    import { darfSchliessen, speichern } from "./speichern";
    import Zahlentabelle from "./Zahlentabelle.svelte";
    import Zahlenzelle from "./Zahlenzelle.svelte";

    interface Props {
        jahr: string;
        kursjahrgang: Kursjahrgang;
        onfertig: () => void;
        onclose: () => void;
    }

    let { jahr, kursjahrgang, onfertig, onclose }: Props = $props();

    // svelte-ignore state_referenced_locally (Anfangswerte; der Dialog wird jedes Mal neu geöffnet)
    const { jahrgang, kurse: vorher } = kursjahrgang;
    const kurse = $state(vorher.map((k) => ({ ...k })));
    let stundenAendern = $state(false);
    let laeuft = $state(false);

    const HOECHSTENS = 20;
    const qPhase = jahrgang > 11;
    const istTutorium = (k: Kurszahl) => k.subject_id === "TUT";
    const summe = (art: "kurse" | "leistungskurse") => kurse.reduce((n, k) => n + k[art], 0);
    const spalten = $derived([...(stundenAendern ? ["Stunden"] : []), ...(qPhase ? ["Grund\u00ADkurse", "Leistungs\u00ADkurse"] : ["Kurse"])]);
    const summen = $derived([...(stundenAendern ? [null] : []), summe("kurse"), ...(qPhase ? [summe("leistungskurse")] : [])]);
    /** Ein geleertes Stundenfeld meint die Zahl von vorher. */
    const fertig = () => kurse.map((k, i) => ({ ...k, stunden: k.stunden || vorher[i].stunden }));

    async function absenden() {
        laeuft = true;
        const gespeichert = await speichern("Kurse", (trotzdem) => planung.setzeKurse(jahr, { jahrgang, kurse: fertig() }, trotzdem));
        laeuft = false;
        if (!gespeichert) return;
        onfertig();
        onclose();
    }

    async function schliessen() {
        if (await darfSchliessen(JSON.stringify(fertig()) !== JSON.stringify(vorher))) onclose();
    }
</script>

<Dialog titel={jahrgangName(jahrgang)} text="Wie viele Kurse hat jedes Fach? Wo nichts steht, gibt es keinen.{qPhase ? ' Leistungskurse haben immer 5 Stunden.' : ''}" onclose={schliessen} breit>
    <Zahlentabelle {spalten} {summen}>
        {#each kurse as k (k.subject_id)}
            {const name = $derived(istTutorium(k) ? "Tutorien" : k.fach)}
            <tr>
                <th scope="row" class="pr-2 text-left font-normal text-on-surface">
                    <span class="block">{name}</span>
                    {#if !stundenAendern}<span class="block text-label-small text-on-surface-variant">{anzahl(k.stunden, "Stunde", "Stunden")}</span>{/if}
                </th>
                {#if stundenAendern}<Zahlenzelle name="{name}, Stunden" stellen={1} bind:wert={k.stunden} ersatz="–" />{/if}
                <Zahlenzelle name={istTutorium(k) || !qPhase ? name : `${name}, Grundkurse`} stellen={2} bind:wert={k.kurse} hoechstens={HOECHSTENS} />
                {#if qPhase && !istTutorium(k)}
                    <Zahlenzelle name="{name}, Leistungskurse" stellen={2} bind:wert={k.leistungskurse} hoechstens={HOECHSTENS} />
                {/if}
            </tr>
        {/each}
    </Zahlentabelle>
    {#snippet aktionen()}
        {#if !stundenAendern}
            <!-- Am Handy eine eigene Zeile, sonst links neben den beiden anderen. -->
            <span class="max-sm:basis-full sm:mr-auto"><Button variant="text" onclick={() => (stundenAendern = true)} disabled={laeuft}>Stunden ändern</Button></span>
        {/if}
        <Button variant="text" onclick={schliessen} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" onclick={absenden} disabled={laeuft}>Speichern</Button>
    {/snippet}
</Dialog>
