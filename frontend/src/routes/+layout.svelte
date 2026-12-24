<!-- Das Root-Layout: wer welche Seite öffnen darf, und was es im Programm nur einmal gibt
     (Snackbar, Rückfrage, der Hinweis ohne Verbindung). Die Navigation bringt die
     App-Hülle mit, routes/(app); Anmeldung, Links aus Mails und Vollbild-Aufgaben haben keine. -->
<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import Verbindungsleiste from "#lib/components/shell/Verbindungsleiste.svelte";
    import BestaetigenDialog from "#lib/components/ui/BestaetigenDialog.svelte";
    import Snackbar from "#lib/components/ui/Snackbar.svelte";
    import { istAdmin, istSchulleitung } from "#lib/constants/roles.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { themeState } from "#lib/state/themeState.svelte.ts";
    import "../app.css";

    let { children }: { children: Snippet } = $props();

    const OHNE_ANMELDUNG = ["/login", "/approval", "/status"];
    const NUR_ADMIN = ["/dashboard/planung", "/dashboard/einstellungen"];
    const beginntMit = (pfade: string[]) => pfade.some((p) => pfad.startsWith(p));
    const pfad = $derived(page.url.pathname);
    const inDerHuelle = $derived(page.route.id?.startsWith("/(app)") === true);

    $effect(() => {
        if (authState.isLoading || beginntMit(OHNE_ANMELDUNG)) return;
        if (!authState.isAuthenticated) {
            // Nach der Anmeldung geht es dorthin zurück, wo man hinwollte.
            const hier = pfad + page.url.search;
            void goto(hier === "/" ? "/login" : `/login?redirect=${encodeURIComponent(hier)}`, { replace: true });
        } else if (pfad.startsWith("/dashboard") && !istSchulleitung(authState.user?.role)) {
            void goto("/", { replace: true });
        } else if (beginntMit(NUR_ADMIN) && !istAdmin(authState.user?.role)) {
            void goto("/dashboard", { replace: true });
        }
    });

    onMount(() => {
        void authState.checkAuth();
        themeState.init();
    });
</script>

<svelte:head>
    <title>Schul-Orga</title>
</svelte:head>

<div class="flex min-h-dvh flex-col bg-surface font-sans text-on-surface">
    {@render children()}
    {#if !inDerHuelle}<Verbindungsleiste />{/if}
</div>
<Snackbar ueberNavigationsleiste={inDerHuelle} />
<BestaetigenDialog />
