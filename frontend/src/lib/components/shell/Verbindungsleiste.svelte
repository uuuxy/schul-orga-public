<!-- Verbindungsleiste.svelte – eine Leiste am unteren Rand, wie in Gmail: ohne Netz, solange der Server
     nicht antwortet, und wenn er nach einem Update ein neues Programm hat. Sonst ist sie nicht da. -->
<script lang="ts">
    import { online } from "svelte/reactivity/window";
    import { updated } from "$app/state";
    import { live } from "#lib/api/live.svelte.ts";
    import Button from "#lib/components/ui/Button.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";

    const getrennt = $derived(online.current === false || live.unterbrochen);
    const text = $derived.by(() => {
        if (online.current === false) return "Keine Internetverbindung.";
        if (live.unterbrochen) return "Keine Verbindung zum Server. Was andere ändern, erscheint erst später.";
        return updated.current ? "Schul-Orga wurde erneuert." : "";
    });
</script>

<div role="status" class="no-print sticky bottom-0 z-50">
    {#if text}
        <div class="flex min-h-12 items-center justify-center gap-2 bg-inverse-surface px-4 py-1 text-sm text-inverse-on-surface">
            {#if getrennt}<Icon name="cloud_off" />{/if}
            <span>{text}</span>
            {#if !getrennt}
                <Button variant="text" class="text-inverse-primary" onclick={() => location.reload()}>Neu laden</Button>
            {/if}
        </div>
    {/if}
</div>
