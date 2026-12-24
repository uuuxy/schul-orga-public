<!--
    BestaetigenDialog.svelte – zeigt die offene Frage aus bestaetigen(). Steht einmal im Layout.

    Escape und ein Klick neben das Fenster gelten wie „Abbrechen“. Den Fokus setzt der Browser
    auf den ersten Knopf, also auf „Abbrechen“: Ein versehentliches Enter löscht nichts.
-->
<script lang="ts">
    import Button from "./Button.svelte";
    import Dialog from "./Dialog.svelte";
    import { bestaetigenState } from "#lib/state/bestaetigenState.svelte.ts";
</script>

{#if bestaetigenState.offen}
    {const frage = $derived(bestaetigenState.offen)}
    <Dialog titel={frage.titel} text={frage.text} onclose={() => frage.antworten(false)}>
        {#snippet aktionen()}
            <Button variant="text" onclick={() => frage.antworten(false)}>Abbrechen</Button>
            <Button variant="text" onclick={() => frage.antworten(true)}>{frage.bestaetigen}</Button>
        {/snippet}
    </Dialog>
{/if}
