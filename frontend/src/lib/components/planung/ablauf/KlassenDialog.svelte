<!-- KlassenDialog.svelte – wie viele Klassen ein Jahrgang in einem Zweig hat und, auf Wunsch, wie
     viele Stunden jedes Fach; oder, ohne gruppe, neue Klassen zu denen, die es schon gibt. Die Namen
     (5g1, 5g2 …) vergibt der Server. Sind wegfallende Klassen schon verplant, fragt der Dialog nach. -->
<script lang="ts">
    import { planung } from "#lib/api/planung.ts";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import SegmentedToggle from "#lib/components/common/SegmentedToggle.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import type { Klassengruppe } from "#lib/models/api.gen.ts";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";
    import { branchDisplayNames } from "../zweige";
    import { gruppenName } from "./ablaufTexte";
    import { darfSchliessen, speichern } from "./speichern";
    import Zahlentabelle from "./Zahlentabelle.svelte";
    import Zahlenzelle from "./Zahlenzelle.svelte";

    interface Props {
        jahr: string;
        /** Fehlt sie, kommen Klassen dazu: Dann wählt man auch Zweig und Jahrgang. */
        gruppe?: Klassengruppe;
        /** Alle Klassen, die es in diesem Schuljahr schon gibt. */
        gruppen: Klassengruppe[];
        onfertig: () => void;
        onclose: () => void;
    }

    let { jahr, gruppe, gruppen, onfertig, onclose }: Props = $props();

    // svelte-ignore state_referenced_locally (Anfangswerte; der Dialog wird jedes Mal neu geöffnet)
    let zweig = $state(gruppe?.zweig ?? "G");
    // svelte-ignore state_referenced_locally
    let jahrgang = $state(String(gruppe?.jahrgang ?? 5));
    // svelte-ignore state_referenced_locally
    let zahl = $state<string | number>(gruppe?.klassen.length ?? 1);
    // svelte-ignore state_referenced_locally
    const vorher = gruppe?.stunden ?? [];
    const stunden = $state(vorher.map((f) => ({ ...f })));
    let stundenAendern = $state(false);
    let laeuft = $state(false);
    const stundenGeaendert = () => JSON.stringify(stunden) !== JSON.stringify(vorher);

    /** Jahrgänge, für die der Zweig eine Stundentafel hat. */
    const STUFEN: Record<string, [von: number, bis: number]> = { F: [5, 6], G: [5, 10], R: [5, 10], H: [5, 9] };
    const ZWEIGE = Object.keys(STUFEN).map((value) => ({ value, label: branchDisplayNames[value] }));
    const stufen = $derived.by(() => {
        const [von, bis] = STUFEN[zweig] ?? [5, 10];
        return Array.from({ length: bis - von + 1 }, (_, i) => String(von + i)).map((value) => ({ value, label: value }));
    });

    function zweigGewechselt() {
        if (!stufen.some((s) => s.value === jahrgang)) jahrgang = stufen[0].value;
    }

    /** Neue Klassen kommen zu diesen dazu: Der Server bekommt die Zahl aller. */
    const schonDa = $derived(gruppe ? [] : (gruppen.find((g) => g.zweig === zweig && String(g.jahrgang) === jahrgang)?.klassen ?? []));
    const hinweis = $derived(schonDa.length ? `Es gibt schon ${schonDa.join(", ")}. Sie bleiben.` : "Bisher gibt es hier keine Klassen.");

    async function absenden() {
        laeuft = true;
        const klassen = { jahrgang: Number(jahrgang), zweig, anzahl: schonDa.length + Number(zahl), ...(stundenGeaendert() && { stunden }) };
        const gespeichert = await speichern("Klassen", (trotzdem) => planung.setzeKlassen(jahr, klassen, trotzdem));
        laeuft = false;
        if (!gespeichert) return;
        onfertig();
        onclose();
    }

    async function schliessen() {
        if (await darfSchliessen(stundenGeaendert())) onclose();
    }
</script>

<Dialog titel={gruppe ? gruppenName(gruppe) : `Klassen für ${jahr} hinzufügen`} onclose={schliessen} breit>
    <form id="klassen-form" novalidate class="flex flex-col gap-5" onsubmit={wennVollstaendig(absenden)}>
        {#if !gruppe}
            <div role="group" aria-label="Zweig">
                <SegmentedToggle options={ZWEIGE} bind:value={zweig} onchange={zweigGewechselt} />
            </div>
            <div role="group" aria-label="Jahrgang">
                <SegmentedToggle options={stufen} bind:value={jahrgang} />
            </div>
        {/if}
        <FloatingLabelInput
            id="klassen-zahl"
            label={gruppe ? "Anzahl Klassen" : "Neue Klassen"}
            hint={gruppe ? undefined : hinweis}
            type="number"
            inputmode="numeric"
            min={gruppe ? 0 : 1}
            max={20 - schonDa.length}
            step={1}
            bind:value={zahl}
            required
        />
    </form>
    {#if stundenAendern}
        <p class="text-sm text-on-surface-variant">Stunden in der Woche, für jede dieser Klassen. Sie gelten ab {jahr} und für die Schuljahre danach.</p>
        <Zahlentabelle spalten={["Stunden"]}>
            {#each stunden as f (f.subject_id)}
                <tr>
                    <th scope="row" class="pr-2 text-left font-normal text-on-surface">{f.fach}</th>
                    <Zahlenzelle name="{f.fach}, Stunden" stellen={1} bind:wert={f.stunden} />
                </tr>
            {/each}
        </Zahlentabelle>
    {/if}
    {#snippet aktionen()}
        {#if gruppe && !stundenAendern}
            <!-- Am Handy eine eigene Zeile, sonst links neben den beiden anderen, wie bei den Kursen. -->
            <span class="max-sm:basis-full sm:mr-auto"><Button variant="text" onclick={() => (stundenAendern = true)} disabled={laeuft}>Stunden ändern</Button></span>
        {/if}
        <Button variant="text" onclick={schliessen} disabled={laeuft}>Abbrechen</Button>
        <Button variant="text" type="submit" form="klassen-form" disabled={laeuft}>{gruppe ? "Speichern" : "Hinzufügen"}</Button>
    {/snippet}
</Dialog>
