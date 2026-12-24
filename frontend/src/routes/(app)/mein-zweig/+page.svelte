<!-- /mein-zweig – die Schultermine des eigenen Zweigs für die Zweigleitung und ihre Vertretung
     (Einstellungen → Abteilungen), angemeldet mit dem eigenen Schulkonto. -->
<script lang="ts">
    import Zweigtermine from "#lib/components/kalender/Zweigtermine.svelte";
    import MeineSeite from "#lib/components/shell/MeineSeite.svelte";
</script>

<MeineSeite titel="Mein Zweig">
    <div class="rounded-2xl bg-surface-container-lowest p-4 sm:p-6"><Zweigtermine /></div>
</MeineSeite>
