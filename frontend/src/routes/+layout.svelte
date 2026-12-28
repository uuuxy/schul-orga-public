<!-- Das Root-Layout: wer welche Seite öffnen darf, und was es im Programm nur einmal gibt
     (Snackbar, Rückfrage, der Hinweis ohne Verbindung). Die Navigation bringt die
     App-Hülle mit, routes/(app); Anmeldung, Links aus Mails und Vollbild-Aufgaben haben keine.
     Antwortet der Server beim Öffnen nicht, steht hier das und „Erneut versuchen“. -->
<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import { goto } from "$app/navigation";
    import { page } from "$app/state";
    import Verbindungsleiste from "#lib/components/shell/Verbindungsleiste.svelte";
    import BestaetigenDialog from "#lib/components/ui/BestaetigenDialog.svelte";
    import Ladezustand from "#lib/components/ui/Ladezustand.svelte";
    import Snackbar from "#lib/components/ui/Snackbar.svelte";
    import { istAdmin, istSchulleitung } from "#lib/constants/roles.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { themeState } from "#lib/state/themeState.svelte.ts";
    import "../app.css";

    let { children }: { children: Snippet } = $props();

    const LINKS_AUS_MAILS = ["/approval", "/status"];
    const OHNE_ANMELDUNG = ["/login", ...LINKS_AUS_MAILS];
    const NUR_ADMIN = ["/dashboard/planung", "/dashboard/einstellungen"];
    const beginntMit = (pfade: string[]) => pfade.some((p) => pfad.startsWith(p));
    const pfad = $derived(page.url.pathname);
    const unerreichbar = $derived(authState.unerreichbar && !beginntMit(LINKS_AUS_MAILS));
    const inDerHuelle = $derived(page.route.id?.startsWith("/(app)") === true && !unerreichbar);

    $effect(() => {
        if (authState.isLoading || unerreichbar || beginntMit(OHNE_ANMELDUNG)) return;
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
    {#if unerreichbar}
        <main class="mx-auto flex w-full max-w-md flex-1 flex-col justify-center p-4">
            <Ladezustand laedt={false} fehler="Der Server antwortet gerade nicht. Bitte versuchen Sie es gleich noch einmal." onerneut={authState.checkAuth} />
        </main>
    {:else}
        {@render children()}
    {/if}
    {#if !inDerHuelle}<Verbindungsleiste />{/if}
</div>
<Snackbar ueberNavigationsleiste={inDerHuelle} />
<BestaetigenDialog />
