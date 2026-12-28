<!-- Die Anmeldung mit dem Schulkonto (E-Mail-Adresse und Passwort des Postfachs). -->
<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { match } from "$app/paths";
    import { apiClient } from "#lib/api/client.ts";
    import { fehlertext } from "#lib/api/errors.ts";
    import FloatingLabelInput from "#lib/components/common/FloatingLabelInput.svelte";
    import Button from "#lib/components/ui/Button.svelte";
    import Hinweis from "#lib/components/ui/Hinweis.svelte";
    import { istSchulleitung } from "#lib/constants/roles.ts";
    import { authState } from "#lib/state/authState.svelte.ts";
    import { eigenerPfad } from "#lib/utils/eigenerPfad.ts";
    import { wennVollstaendig } from "#lib/utils/feldpruefung.svelte.ts";

    const endung = $derived(authState.domain && `@${authState.domain}`);
    let password = $state("");
    let username = $state("");
    let laeuft = $state(false);
    let dauert = $state(false); // Nach falschen Passwörtern bremst der Mailserver alle, bis zu 15 Sekunden.
    let fehler = $state("");
    let namensfeld: FloatingLabelInput;

    // Wer die ganze Adresse eintippt oder ausfüllen lässt, hat sie sonst doppelt dastehen.
    $effect(() => {
        if (endung && username.toLowerCase().endsWith(endung)) username = username.slice(0, -endung.length);
    });

    async function anmelden(): Promise<void> {
        const sonst = "Die Anmeldung hat nicht geklappt. Bitte versuchen Sie es noch einmal.";
        laeuft = true;
        fehler = "";
        const uhr = setTimeout(() => (dauert = true), 3000);
        try {
            await apiClient.post("/auth/imap-login", { username, password });
            // Wer angemeldet ist, sagt nur /auth/check, wie nach dem Neuladen; danach führt der $effect weiter.
            if (!(await authState.checkAuth())) fehler = sonst;
        } catch (e) {
            fehler = fehlertext(e, sonst);
        }
        clearTimeout(uhr);
        dauert = laeuft = false;
    }

    /** Zurück zur Seite, die die Anmeldung verlangt hat; gibt es sie nicht, zur Startseite der Rolle.
     *  Das Programm lädt dabei neu: Am Rechner im Lehrerzimmer ist dann alles weg, was die Seiten für
     *  die vorige Person geladen haben. */
    async function weiter(): Promise<void> {
        const start = istSchulleitung(authState.user?.role) ? "/dashboard" : "/";
        const ziel = eigenerPfad(new URLSearchParams(location.search).get("redirect"), start);
        location.replace((await match(ziel)) ? ziel : start);
    }

    $effect(() => {
        if (!authState.isLoading && authState.isAuthenticated) void untrack(weiter);
    });
    onMount(() => namensfeld.focus());
</script>

<svelte:head>
    <title>Anmelden · Schul-Orga</title>
</svelte:head>

<main class="flex flex-1 items-center justify-center bg-surface-container p-4 max-sm:items-start max-sm:bg-surface-container-lowest">
    <form novalidate onsubmit={wennVollstaendig(anmelden)} class="w-full max-w-md space-y-6 rounded-3xl bg-surface-container-lowest p-4 sm:p-10">
        <div class="flex flex-col items-center gap-2 text-center">
            <!-- Das Logo hat einen weißen Grund. Dunkel: umkehren, die Farbe zurückdrehen, Schwarz durchsichtig. -->
            <img src="/logo-light.png" alt="" class="h-24 w-24 object-contain dark:mix-blend-screen dark:hue-rotate-180 dark:invert" />
            <h1 class="text-2xl text-on-surface">Schul-Orga</h1>
            <p class="text-sm text-on-surface-variant">Mit dem Schulkonto anmelden</p>
        </div>

        {#if fehler}
            <p role="alert" class="rounded-2xl bg-error-container p-4 text-sm text-on-error-container">{fehler}</p>
        {/if}

        <div class="space-y-4">
            <FloatingLabelInput
                bind:this={namensfeld}
                id="username"
                label="Schul-E-Mail-Adresse"
                suffix={endung}
                autocomplete="username"
                autocapitalize="none"
                spellcheck="false"
                bind:value={username}
                required
            />
            <FloatingLabelInput id="password" type="password" label="E-Mail-Passwort" bind:value={password} autocomplete="current-password" required />
        </div>

        <Button type="submit" class="w-full" disabled={laeuft}>{laeuft ? "Wird geprüft …" : "Anmelden"}</Button>

        {#if dauert}
            <Hinweis icon="schedule" rolle="status">Der Mailserver der Schule lässt sich gerade Zeit. Bitte warten Sie, es kann bis zu 20 Sekunden dauern.</Hinweis>
        {/if}
    </form>
</main>
