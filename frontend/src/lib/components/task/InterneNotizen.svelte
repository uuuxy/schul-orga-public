<!-- InterneNotizen.svelte – Notizen der Schulleitung zu einem Antrag. Sie speichern sich selbst: kurz
     nach dem letzten Anschlag, beim Verlassen des Feldes und beim Wechsel zu einem anderen Antrag.
     Ändert sie jemand anderes, steht das hier, außer man schreibt gerade selbst. -->
<script lang="ts">
    import { onDestroy, untrack } from "svelte";
    import { anmerkungen } from "#lib/api/anmerkungen.ts";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";

    let { taskId, notizen }: { taskId: number; notizen: string } = $props();

    const PAUSE_MS = 1000;
    const id = untrack(() => taskId);
    let text = $state(untrack(() => notizen));
    let gespeichert = $state(untrack(() => notizen));
    let fehler = $state(false);
    /** Erst nach dem ersten eigenen Speichern sagt das Feld „Gespeichert“. */
    let gesichert = $state(false);
    let uhr: ReturnType<typeof setTimeout> | undefined;

    $effect(() => {
        const neu = notizen;
        untrack(() => {
            if (text === gespeichert) text = neu;
            gespeichert = neu;
        });
    });

    async function speichern(): Promise<void> {
        clearTimeout(uhr);
        const stand = text;
        if (stand === gespeichert) return;
        try {
            await anmerkungen.notizenSpeichern(id, stand);
            gespeichert = stand;
            gesichert = true;
            fehler = false;
        } catch {
            fehler = true;
        }
    }

    function spaeterSpeichern(): void {
        clearTimeout(uhr);
        uhr = setTimeout(speichern, PAUSE_MS);
    }

    onDestroy(() => void speichern());
</script>

<FloatingLabelTextarea
    id="interne_notizen_{id}"
    label="Interne Notizen"
    bind:value={text}
    rows={2}
    hint={text !== gespeichert ? "Wird gespeichert …" : gesichert ? "Gespeichert" : "Sieht nur die Schulleitung, speichert sich von selbst."}
    error={fehler ? "Nicht gespeichert. Prüfen Sie die Internetverbindung." : undefined}
    oninput={spaeterSpeichern}
    onblur={speichern}
/>
