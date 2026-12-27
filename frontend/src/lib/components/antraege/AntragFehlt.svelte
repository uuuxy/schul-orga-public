<!-- AntragFehlt.svelte – statt der Detailansicht, wenn es den Antrag aus der Adresse nicht mehr gibt. -->
<script lang="ts">
    import Leerzustand from "#lib/components/ui/Leerzustand.svelte";

    let { liste }: { liste: string } = $props();
</script>

<Leerzustand icon="search_off" titel="Diesen Antrag gibt es nicht mehr" hinweis="Alte Anträge löscht das Programm nach der eingestellten Frist aus dem Archiv.">
    <a href={liste} class="btn-tonal no-underline">Zur Liste</a>
</Leerzustand>
