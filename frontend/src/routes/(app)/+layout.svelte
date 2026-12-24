<!-- Die App-Hülle, dieselbe für Lehrkräfte, Stellen und Schulleitung: am großen Bildschirm die
     Navigation links, am Handy oben Name und Konto, unten die Navigation. Die Seiten der
     Schulleitung füllen das Fenster und scrollen in sich (Liste neben Detail), die eigenen Seiten
     scrollen als Ganzes. Ob jemand eine Seite öffnen darf, prüft das Root-Layout. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import { page } from "$app/state";
    import KontoMenue from "#lib/components/shell/KontoMenue.svelte";
    import Navigation from "#lib/components/shell/Navigation.svelte";
    import Verbindungsleiste from "#lib/components/shell/Verbindungsleiste.svelte";
    import { eigeneSeiten, zieleLehrkraft, zieleSchulleitung, type Ziel } from "#lib/components/shell/ziele.ts";
    import Icon from "#lib/components/ui/Icon.svelte";
    import { istAdmin, istSchulleitung } from "#lib/constants/roles.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { inboxState } from "#lib/state/inboxState.svelte.ts";
    import { persoenlich } from "#lib/state/persoenlich.svelte.ts";

    let { children }: { children: Snippet } = $props();

    const WUENSCHE: Ziel = { href: "/meine-wuensche", label: "Meine Einsatzwünsche", icon: "assignment" };

    const angemeldet = $derived(!authState.isLoading && authState.isAuthenticated);
    const leitung = $derived(istSchulleitung(authState.user?.role));
    /** Steht unter Einstellungen → Lehrkräfte; nur wer ein Kürzel hat, kommt in der Planung vor. */
    const lehrkraft = $derived(authState.kuerzel !== "");
    const fensterfuellend = $derived(page.url.pathname.startsWith("/dashboard"));

    const eigenes = $derived({
        beteiligt: persoenlich.freigaben.length > 0,
        gefragt: persoenlich.gefragt.length,
        zweigleitung: authState.user?.zweigleitung === true,
        unterricht: lehrkraft && !!persoenlich.phase?.veroeffentlicht,
    });
    const ziele = $derived(leitung ? zieleSchulleitung(inboxState.decideTotal, istAdmin(authState.user?.role)) : zieleLehrkraft(eigenes));
    const imKonto = $derived([...(leitung ? eigeneSeiten(eigenes) : []), ...(lehrkraft ? [WUENSCHE] : [])]);

    $effect(() => {
        if (angemeldet) return persoenlich.start();
    });
    $effect(() => {
        if (angemeldet && leitung) return inboxState.start();
    });
</script>

{#snippet konto()}<KontoMenue seiten={imKonto} />{/snippet}

{#if angemeldet}
    <div class="flex bg-surface {fensterfuellend ? 'h-dvh overflow-hidden' : 'min-h-dvh'}">
        <Navigation art="rail" {ziele} {konto} />
        <div class="flex min-w-0 flex-1 flex-col">
            <div class="no-print sticky top-0 z-20 flex h-14 shrink-0 items-center gap-2 border-b border-outline-variant/40 bg-surface pr-2 pl-4 md:hidden">
                <Icon name="school" groesse={24} class="text-primary" />
                <span class="flex-1 text-base font-semibold text-on-surface">Schul-Orga</span>
                {@render konto()}
            </div>
            {#if fensterfuellend}
                <main class="flex min-h-0 flex-1 flex-col overflow-hidden">{@render children()}</main>
            {:else}
                {@render children()}
            {/if}
            <div class="no-print sticky bottom-0 z-30 shrink-0">
                <Verbindungsleiste />
                <Navigation art="bar" {ziele} />
            </div>
        </div>
    </div>
{:else}
    <p class="flex min-h-dvh items-center justify-center text-sm text-on-surface-variant" role="status">Anmeldung wird geprüft …</p>
{/if}
