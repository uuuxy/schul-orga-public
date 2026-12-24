<!-- FormSuccess.svelte – was nach dem Abschicken zu sehen ist: dass der Antrag angekommen ist, und wie
     es weitergeht. -->
<script lang="ts">
    import MeineSeite from "#lib/components/shell/MeineSeite.svelte";
    import Icon from "#lib/components/ui/Icon.svelte";
</script>

<MeineSeite titel="Antrag eingereicht">
    <div class="flex flex-col items-center gap-4 rounded-2xl bg-surface-container-lowest px-6 py-10 text-center" role="status">
        <Icon name="check_circle" gefuellt groesse={48} class="text-success" />
        <p class="max-w-md text-base text-on-surface">
            Eine Bestätigung kommt gleich per <span class="whitespace-nowrap">E-Mail</span>, die nächste, sobald entschieden ist.
        </p>
        <p class="max-w-md text-sm text-on-surface-variant">
            Manche Anträge gehen zuerst an eine Stelle, etwa die Zweigleitung oder den Hausmeister. Danach entscheidet die
            Schulleitung. Wo Ihrer gerade liegt, sehen Sie jederzeit unter „Meine Anträge“.
        </p>
        <div class="mt-2 flex flex-wrap items-center justify-center gap-3">
            <a href="/" class="btn-text no-underline">Noch einen Antrag stellen</a>
            <a href="/meine-antraege" class="btn-primary no-underline">Zu meinen Anträgen</a>
        </div>
    </div>
</MeineSeite>
