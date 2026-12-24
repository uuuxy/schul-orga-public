<!-- SchrittVorbereiten.svelte – Schritt 1 der Planungsseite: Klassen, Kurse und Fächer. -->
<script lang="ts">
    import Button from "#lib/components/ui/Button.svelte";
    import Liste from "#lib/components/ui/Liste.svelte";
    import type { Ablauf } from "#lib/models/api.gen.ts";
    import { planungsAdresse } from "./adresse";
    import { faecherStand, klassenStand } from "./ablaufTexte";
    import AblaufZeile from "./AblaufZeile.svelte";
    import FaecherImport from "./FaecherImport.svelte";
    import type { Steuerung } from "./useJahresstand.svelte";

    let { ablauf, stand }: { ablauf: Steuerung; stand: Ablauf } = $props();

    let importOffen = $state(false);
    const klassen = $derived(klassenStand(stand));
    const faecher = $derived(faecherStand(stand));
</script>

<Liste titel="1. Vorbereiten" hinweis="Welche Klassen es gibt und wer was unterrichten kann.">
    <AblaufZeile titel="Klassen und Kurse" zustand={klassen.zustand} text={klassen.text}>
        <a href={planungsAdresse(stand.school_year, "klassen")} class="{klassen.zustand === 'fertig' ? 'btn-text' : 'btn-tonal'} shrink-0 text-sm no-underline" aria-label="Klassen und Kurse bearbeiten">Bearbeiten</a>
    </AblaufZeile>
    <AblaufZeile titel="Fächer der Lehrkräfte" zustand={faecher.zustand} text={faecher.text}>
        <Button variant="text" class="shrink-0 text-sm" aria-label="Fächer importieren" onclick={() => (importOffen = true)}>Importieren</Button>
    </AblaufZeile>
</Liste>

{#if importOffen}
    <FaecherImport {ablauf} onclose={() => (importOffen = false)} />
{/if}
