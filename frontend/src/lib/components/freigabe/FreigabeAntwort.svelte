<!-- FreigabeAntwort.svelte – Unten im Antrag einer Stelle: ihre Antwort, bis zur Entscheidung
     auch noch einmal anders, danach nur noch, wie es ausging. Derselbe Baustein für den Link aus
     der Mail und „Meine Freigaben“; wie geantwortet wird, bestimmt die Seite (antworten). -->
<script lang="ts">
    import Button from "#lib/components/ui/Button.svelte";
    import AntwortFormular from "./AntwortFormular.svelte";
    import { freigabeLage } from "./freigabeLage";
    import type { Beteiligung, Task } from "#lib/models/task.ts";

    interface Props {
        beteiligung: Beteiligung;
        /** Stand und Rechte des Antrags: Antworten geht, solange der Server es erlaubt. */
        antrag: Pick<Task, "status" | "darf">;
        antworten: (zustimmung: boolean, text: string) => Promise<void>;
        /** Rahmen je Seite: unten fest auf der Link-Seite, in der Karte bei „Meine Freigaben“. */
        class?: string;
    }

    let { beteiligung, antrag, antworten, class: rahmen = "" }: Props = $props();

    const lage = $derived(freigabeLage(beteiligung, antrag));
    let aendern = $state(false);

    async function speichern(zustimmung: boolean, text: string): Promise<void> {
        await antworten(zustimmung, text);
        aendern = false;
    }
</script>

<section aria-label="Ihre Antwort" class={rahmen}>
    {#if lage.art === "hinweis"}
        <p class="text-sm text-on-surface">{lage.text}</p>
    {:else if lage.art === "beantwortet" && !aendern}
        <div class="flex flex-wrap items-center justify-between gap-3">
            <p class="text-sm text-on-surface">{lage.text}</p>
            <Button variant="text" onclick={() => (aendern = true)}>Antwort ändern</Button>
        </div>
    {:else}
        <AntwortFormular antworten={speichern} onabbrechen={aendern ? () => (aendern = false) : undefined} />
    {/if}
</section>
