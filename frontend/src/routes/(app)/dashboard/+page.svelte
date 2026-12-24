<script lang="ts">
    /**
     * /dashboard – „Anträge" mit den Reitern Eingang (Standard) und Alle,
     * Startseite der Schulleitung (docs/ERLEDIGT.md, Schritt 2).
     *
     * Alte Lesezeichen zeigten auf umgeschaltete Ansichten (/dashboard#settings,
     * #planung, #planung/cockpit, #branches); sie führen auf die neuen Seiten.
     */
    import { onMount } from "svelte";
    import { goto } from "$app/navigation";
    import AntraegeSeite from "#lib/components/antraege/AntraegeSeite.svelte";

    const ALTE_ADRESSEN: Record<string, string> = {
        "#settings": "/dashboard/einstellungen",
        "#planung": "/dashboard/planung",
        "#planung/cockpit": "/dashboard/planung?ansicht=cockpit",
        "#branches": "/dashboard/kalender/zweige",
    };

    onMount(() => {
        const ziel = ALTE_ADRESSEN[window.location.hash];
        if (ziel) goto(ziel, { replace: true });
    });
</script>

<AntraegeSeite />
