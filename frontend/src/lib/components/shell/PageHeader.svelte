<!-- PageHeader.svelte – Kopf einer Seite der Schulleitung (M3 Top App Bar).
     Titel, eine Zeile Erklärung, rechts die Werkzeuge genau dieser Seite;
     darunter optional eine zweite Zeile (Reiter, Filter). Setzt auch den
     Fenstertitel, damit Tabs und Verlauf sprechende Namen tragen. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "#lib/components/ui/Icon.svelte";

    interface Props {
        title: string;
        subtitle?: string;
        /** Pfeil vor dem Titel, wenn die Seite zu einer anderen gehört. */
        zurueck?: { href: string; label: string };
        actions?: Snippet;
        children?: Snippet;
    }

    let { title, subtitle, zurueck, actions, children }: Props = $props();
</script>

<svelte:head>
    <title>{title} · Schul-Orga</title>
</svelte:head>

<header class="shrink-0 border-b border-outline-variant/40 bg-surface px-4 pt-4 pb-3 md:px-6">
    <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
        {#if zurueck}
            <a href={zurueck.href} class="btn-icon -ml-2 -mr-2" aria-label={zurueck.label}><Icon name="arrow_back" groesse={24} /></a>
        {/if}
        <div class="min-w-0 flex-1 basis-64">
            <h1 class="text-xl text-on-surface">{title}</h1>
            {#if subtitle}
                <p class="text-sm text-on-surface-variant">{subtitle}</p>
            {/if}
        </div>
        {#if actions}
            <div class="flex flex-wrap items-center gap-2 max-sm:w-full">{@render actions()}</div>
        {/if}
    </div>
    {#if children}
        <div class="mt-3">{@render children()}</div>
    {/if}
</header>
