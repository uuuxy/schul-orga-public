<!-- KlassenfahrtHinweis.svelte – Klassenfahrten laufen nicht über das Programm, sondern über das
     Formular der Schule zum Ausfüllen (static/files). -->
<script lang="ts">
    import Icon from "#lib/components/ui/Icon.svelte";
</script>

<div class="flex flex-col items-center gap-4 rounded-2xl bg-surface-container-lowest px-6 py-10 text-center">
    <Icon name="picture_as_pdf" groesse={48} class="text-on-surface-variant" />
    <p class="max-w-md text-base text-on-surface">
        Klassenfahrten beantragen Sie mit dem Formular „Antrag auf Genehmigung einer Schulfahrt“, zum Ausfüllen und
        Unterschreiben.
    </p>
    <p class="max-w-md text-sm text-on-surface-variant">Verbindlich buchen dürfen Sie erst, wenn die Fahrt genehmigt ist.</p>
    <a href="/files/klassenfahrt_antrag.pdf" target="_blank" rel="noopener noreferrer" class="btn-primary no-underline">
        Formular öffnen (PDF)
    </a>
</div>
