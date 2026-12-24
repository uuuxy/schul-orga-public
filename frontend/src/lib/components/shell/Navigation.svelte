<!-- Navigation.svelte – Hauptnavigation (Material 3), dieselbe für alle: ab md eine Navigation Rail
     links (96 statt 80 px, „Einstellungen“ ist länger als englische Beschriftungen), schmaler eine
     Navigation Bar unten. Echte Links statt umgeschalteter Ansichten: Zurück-Knopf, Neuladen und
     Links aus E-Mails funktionieren. Welche Ziele jemand hat, steht in ziele.ts. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
    import Zaehler from "#lib/components/ui/Zaehler.svelte";
    import { page } from "$app/state";
    import { istAktiv, vorgelesen, type Ziel } from "./ziele";

    interface Props {
        ziele: Ziel[];
        art: "rail" | "bar";
        /** Unten in der Rail: das Konto. */
        konto?: Snippet;
    }

    let { ziele, art, konto }: Props = $props();
</script>

{#snippet symbol(ziel: Ziel, aktiv: boolean, breite: string)}
    <span
        class="m3-state relative flex h-8 {breite} items-center justify-center rounded-full transition-colors duration-200
            {aktiv ? 'bg-secondary-container text-on-secondary-container' : 'text-on-surface-variant'}"
    >
        <!-- M3: gefülltes Symbol für das aktive Ziel, Umriss für die übrigen. -->
        <Icon name={ziel.icon} gefuellt={aktiv} groesse={24} />
        {#if ziel.zahl}<Zaehler wert={ziel.zahl} class="absolute -top-1 left-1/2 ml-1" />{/if}
    </span>
{/snippet}

{#if art === "rail"}
    <nav class="no-print sticky top-0 hidden h-dvh w-24 shrink-0 flex-col items-center border-r border-outline-variant/40 bg-surface py-4 md:flex" aria-label="Hauptnavigation">
        <a href={ziele[0].href} class="mb-6 flex h-12 w-12 items-center justify-center rounded-2xl bg-primary text-on-primary shadow-sm" title="Schul-Orga" aria-label="Schul-Orga, Startseite">
            <Icon name="school" groesse={24} />
        </a>
        <ul class="flex flex-1 flex-col items-center gap-3">
            {#each ziele as ziel (ziel.href)}
                {const aktiv = $derived(istAktiv(ziel, page.url.pathname))}
                <li>
                    <a
                        href={ziel.href}
                        class="flex w-24 flex-col items-center gap-1 rounded-2xl px-2 py-0.5 text-center text-xs font-semibold {aktiv ? 'text-on-surface' : 'text-on-surface-variant'}"
                        aria-label={vorgelesen(ziel)}
                        aria-current={aktiv ? "page" : undefined}
                    >
                        {@render symbol(ziel, aktiv, "w-14")}
                        {ziel.label}
                    </a>
                </li>
            {/each}
        </ul>
        {@render konto?.()}
    </nav>
{:else}
    <nav class="no-print flex h-20 items-stretch border-t border-outline-variant/40 bg-surface-container pb-[env(safe-area-inset-bottom)] md:hidden" aria-label="Hauptnavigation">
        {#each ziele as ziel (ziel.href)}
            {const aktiv = $derived(istAktiv(ziel, page.url.pathname))}
            <a
                href={ziel.href}
                class="flex min-w-0 flex-1 flex-col items-center justify-center gap-1 text-xs tracking-normal whitespace-nowrap {aktiv ? 'font-semibold text-on-surface' : 'font-medium text-on-surface-variant'}"
                aria-label={vorgelesen(ziel)}
                aria-current={aktiv ? "page" : undefined}
            >
                {@render symbol(ziel, aktiv, "w-16")}
                {ziel.kurz ?? ziel.label}
            </a>
        {/each}
    </nav>
{/if}
