<!-- ArtFormular.svelte – das Formular zur Antragsart; ohne eigenes das allgemeine. -->
<script lang="ts">
    import type { Component } from "svelte";
    import type { AntragsLogik } from "#lib/logic/antragsLogik.svelte.ts";
    import { hatFormular, type MitFormular } from "#lib/logic/formulararten.ts";
    import AllgemeinesForm from "./arten/AllgemeinesForm.svelte";
    import MitteilungForm from "./arten/MitteilungForm.svelte";
    import RaumaenderungForm from "./arten/RaumaenderungForm.svelte";
    import TagesexkursionForm from "./arten/TagesexkursionForm.svelte";
    import UnterrichtsbesuchForm from "./arten/UnterrichtsbesuchForm.svelte";
    import VeranstaltungForm from "./arten/VeranstaltungForm.svelte";
    import WeihnachtsfeierForm from "./arten/WeihnachtsfeierForm.svelte";

    let { form }: { form: AntragsLogik } = $props();

    // Jedes Formular kennt den Typ seiner Angaben; hier steht erst mit der Art fest, welcher es ist.
    // eslint-disable-next-line @typescript-eslint/no-explicit-any -- siehe Kommentar oben
    const FORMULARE: Record<MitFormular, Component<any, any, any>> = {
        Tagesexkursion: TagesexkursionForm,
        Veranstaltung: VeranstaltungForm,
        Weihnachtsfeier: WeihnachtsfeierForm,
        Raumänderung: RaumaenderungForm,
        "Mitteilung an die Planung": MitteilungForm,
        Unterrichtsbesuch: UnterrichtsbesuchForm,
    };
    const Formular = $derived(hatFormular(form.art) ? FORMULARE[form.art] : null);
</script>

{#if Formular}
    <Formular {form} bind:data={form.angaben} />
{:else}
    <AllgemeinesForm {form} />
{/if}
