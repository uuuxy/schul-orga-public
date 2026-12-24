<!-- LinkSeite.svelte – der Rahmen der Seiten hinter den Links aus Mails: ohne Anmeldung, deshalb ohne
     Navigation und Konto. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "#lib/components/ui/Icon.svelte";

    interface Props {
        /** Für den Tab des Browsers. */
        titel: string;
        children: Snippet;
        /** Unter der Karte, zentriert. */
        fuss?: Snippet;
    }

    let { titel, children, fuss }: Props = $props();
</script>

<svelte:head>
    <title>{titel} · Schul-Orga</title>
</svelte:head>

<div class="flex min-h-dvh flex-col bg-surface-container">
    <div class="no-print flex h-14 shrink-0 items-center gap-2 border-b border-outline-variant/40 bg-surface px-4">
        <Icon name="school" groesse={24} class="text-primary" />
        <span class="text-base font-semibold text-on-surface">Schul-Orga</span>
    </div>
    <main class="mx-auto w-full max-w-3xl flex-1 px-4 py-6 md:py-10">
        {@render children()}
        {#if fuss}<p class="mt-6 text-center text-sm text-on-surface-variant">{@render fuss()}</p>{/if}
    </main>
</div>
