<!-- ZeitraumDialog.svelte – ein eigener Zeitraum für den Filter: Von und Bis, eines darf fehlen. -->
<script lang="ts">
    import Dialog from "#lib/components/ui/Dialog.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";

    interface Props {
        von: string;
        bis: string;
        onwahl: (von: string, bis: string) => void;
        onclose: () => void;
    }

    let { von: bisherVon, bis: bisherBis, onwahl, onclose }: Props = $props();
    let von = $derived(bisherVon);
    let bis = $derived(bisherBis);
    const id = $props.id();

    /** Vertauschte Enden sind klar gemeint. */
    function anwenden(e: SubmitEvent): void {
        e.preventDefault();
        if (von && bis && von > bis) onwahl(bis, von);
        else onwahl(von, bis);
    }
</script>

<Dialog titel="Zeitraum wählen" text="Gezeigt werden Anträge mit einem Termin in diesem Zeitraum." {onclose}>
    <form id="{id}-form" class="grid gap-4 sm:grid-cols-2" onsubmit={anwenden}>
        <FloatingLabelInput id="{id}-von" type="date" label="Von" bind:value={von} />
        <FloatingLabelInput id="{id}-bis" type="date" label="Bis" bind:value={bis} />
    </form>
    {#snippet aktionen()}
        <Button variant="text" onclick={onclose}>Abbrechen</Button>
        <Button variant="text" type="submit" form="{id}-form">Anwenden</Button>
    {/snippet}
</Dialog>
