<!-- InterneNotizen.svelte – Notizen der Schulleitung zu einem Antrag (logic/notizen.svelte.ts). -->
<script lang="ts">
    import { onDestroy, untrack } from "svelte";
    import FloatingLabelTextarea from "#lib/components/common/FloatingLabelTextarea.svelte";
    import { Notizen } from "#lib/logic/notizen.svelte.ts";

    let { taskId, notizen }: { taskId: number; notizen: string } = $props();

    const feld = untrack(() => new Notizen(taskId, notizen));

    $effect(() => {
        const neu = notizen;
        untrack(() => feld.zeigen(neu));
    });
    onDestroy(feld.speichern);
</script>

<FloatingLabelTextarea
    id="interne_notizen_{taskId}"
    label="Interne Notizen"
    bind:value={feld.text}
    rows={2}
    hint={feld.offen ? "Wird gespeichert …" : feld.gesichert ? "Gespeichert" : "Sieht nur die Schulleitung, speichert sich von selbst."}
    error={feld.fehler ? "Nicht gespeichert. Prüfen Sie die Internetverbindung." : undefined}
    oninput={feld.spaeterSpeichern}
    onblur={feld.speichern}
/>
